import * as vscode from "vscode";
import { spawn } from "node:child_process";

const COMMAND_ID = "goDeclSort.sortDeclarations";
const BINARY_BASENAME = "godeclsort";

const PLATFORM_BINARY_DIR: Record<string, string> = {
  "darwin:arm64": "darwin-arm64",
  "darwin:x64": "darwin-x64",
  "linux:arm64": "linux-arm64",
  "linux:x64": "linux-x64",
  "win32:x64": "win32-x64",
};

type CommandResult =
  | "applied"
  | "no-change"
  | "no-editor"
  | "not-go"
  | "skipped-generated"
  | "cancelled"
  | "stale"
  | "error";

export function activate(context: vscode.ExtensionContext) {
  const disposable = vscode.commands.registerCommand(
    COMMAND_ID,
    async (): Promise<CommandResult> => {
      const editor = vscode.window.activeTextEditor;
      if (!editor) {
        void vscode.window.showInformationMessage(
          "Go Decl Sort: no active editor",
        );
        return "no-editor";
      }

      const document = editor.document;
      if (document.languageId !== "go") {
        void vscode.window.showInformationMessage(
          "Go Decl Sort: active document is not Go",
        );
        return "not-go";
      }

      const sourceText = document.getText();
      if (isGeneratedGoFile(sourceText)) {
        void vscode.window.showInformationMessage(
          "Go Decl Sort: generated file skipped",
        );
        return "skipped-generated";
      }

      let helperBinaryPath: string;
      try {
        helperBinaryPath = await resolveBundledHelperBinaryPath(
          context.extensionUri,
        );
      } catch (error: unknown) {
        void vscode.window.showErrorMessage(
          `Go Decl Sort: bundled helper unavailable: ${toErrorMessage(error)}`,
        );
        return "error";
      }

      const startVersion = document.version;
      const originalSelections = editor.selections.map((selection) => {
        return {
          anchorOffset: document.offsetAt(selection.anchor),
          activeOffset: document.offsetAt(selection.active),
        };
      });

      let sortedText: string;
      try {
        sortedText = await vscode.window.withProgress(
          {
            location: vscode.ProgressLocation.Notification,
            title: "Go Decl Sort: sorting declarations",
            cancellable: true,
          },
          (_progress, token) => runHelper(helperBinaryPath, sourceText, token),
        );
      } catch (error: unknown) {
        if (error instanceof vscode.CancellationError) {
          void vscode.window.showInformationMessage("Go Decl Sort: cancelled");
          return "cancelled";
        }

        void vscode.window.showErrorMessage(
          `Go Decl Sort: helper failed: ${toErrorMessage(error)}`,
        );
        return "error";
      }

      if (document.version !== startVersion) {
        void vscode.window.showWarningMessage(
          "Go Decl Sort: document changed while sorting; skipping apply",
        );
        return "stale";
      }

      if (sortedText === sourceText) {
        return "no-change";
      }

      const fullRange = new vscode.Range(
        document.positionAt(0),
        document.positionAt(sourceText.length),
      );
      const applied = await editor.edit(
        (editBuilder) => {
          editBuilder.replace(fullRange, sortedText);
        },
        { undoStopBefore: true, undoStopAfter: true },
      );

      if (!applied) {
        void vscode.window.showErrorMessage(
          "Go Decl Sort: failed to apply sorted output",
        );
        return "error";
      }

      const updatedDocument = editor.document;
      const maxOffset = updatedDocument.getText().length;
      editor.selections = originalSelections.map(
        ({ anchorOffset, activeOffset }) => {
          const clampedAnchor = Math.min(anchorOffset, maxOffset);
          const clampedActive = Math.min(activeOffset, maxOffset);
          return new vscode.Selection(
            updatedDocument.positionAt(clampedAnchor),
            updatedDocument.positionAt(clampedActive),
          );
        },
      );

      return "applied";
    },
  );

  context.subscriptions.push(disposable);
}

export function deactivate() {}

async function resolveBundledHelperBinaryPath(
  extensionUri: vscode.Uri,
): Promise<string> {
  const platformKey = `${process.platform}:${process.arch}`;
  const binaryDir = PLATFORM_BINARY_DIR[platformKey];
  if (!binaryDir) {
    throw new Error(`unsupported platform: ${platformKey}`);
  }

  const binaryName =
    process.platform === "win32" ? `${BINARY_BASENAME}.exe` : BINARY_BASENAME;
  const binaryUri = vscode.Uri.joinPath(
    extensionUri,
    "binaries",
    binaryDir,
    binaryName,
  );
  if (!(await fileExists(binaryUri))) {
    throw new Error(`missing bundled helper: ${binaryUri.fsPath}`);
  }

  return binaryUri.fsPath;
}

function runHelper(
  helperBinaryPath: string,
  sourceText: string,
  token: vscode.CancellationToken,
): Promise<string> {
  return new Promise<string>((resolve, reject) => {
    const child = spawn(helperBinaryPath, [], {
      stdio: ["pipe", "pipe", "pipe"],
    });

    let cancelled = false;
    const stdoutChunks: Buffer[] = [];
    const stderrChunks: Buffer[] = [];

    const cancelDisposable = token.onCancellationRequested(() => {
      cancelled = true;
      child.kill();
    });

    child.stdout.on("data", (chunk: Buffer) => {
      stdoutChunks.push(chunk);
    });

    child.stderr.on("data", (chunk: Buffer) => {
      stderrChunks.push(chunk);
    });

    child.on("error", (error: NodeJS.ErrnoException) => {
      cancelDisposable.dispose();
      if (error.code === "ENOENT") {
        reject(new Error(`helper binary not found at ${helperBinaryPath}`));
        return;
      }

      reject(error);
    });

    child.on("close", (code, signal) => {
      cancelDisposable.dispose();

      if (cancelled) {
        reject(new vscode.CancellationError());
        return;
      }

      if (code === 0) {
        resolve(Buffer.concat(stdoutChunks).toString("utf8"));
        return;
      }

      const stderr = Buffer.concat(stderrChunks).toString("utf8").trim();
      const failure =
        stderr || `helper exited with code ${String(code ?? signal)}`;
      reject(new Error(failure));
    });

    child.stdin.end(sourceText, "utf8");
  });
}

async function fileExists(uri: vscode.Uri): Promise<boolean> {
  try {
    await vscode.workspace.fs.stat(uri);
    return true;
  } catch {
    return false;
  }
}

function isGeneratedGoFile(sourceText: string): boolean {
  const header = sourceText.slice(0, Math.min(sourceText.length, 4096));
  return /^\/\/ Code generated .* DO NOT EDIT\.?$/m.test(header);
}

function toErrorMessage(error: unknown): string {
  if (error instanceof Error) {
    return error.message;
  }

  return String(error);
}
