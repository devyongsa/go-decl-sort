import { spawn } from "node:child_process";
import { mkdir, readFile } from "node:fs/promises";
import path from "node:path";
import { fileURLToPath } from "node:url";

const scriptDir = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(scriptDir, "..");

async function main() {
  const packageJsonPath = path.join(repoRoot, "package.json");
  const packageJson = JSON.parse(await readFile(packageJsonPath, "utf8"));

  const outDir = path.join(repoRoot, "dist");
  await mkdir(outDir, { recursive: true });

  const outFile = `${packageJson.name}-${packageJson.version}.vsix`;
  const outPath = path.join(outDir, outFile);

  await runCommand(
    npxExecutable(),
    [
      "@vscode/vsce",
      "package",
      "--allow-missing-repository",
      "--skip-license",
      "--no-rewrite-relative-links",
      "-o",
      outPath,
    ],
    {
      cwd: repoRoot,
    },
  );

  process.stdout.write(`VSIX build complete: ${outPath}\n`);
}

function npxExecutable() {
  return process.platform === "win32" ? "npx.cmd" : "npx";
}

function runCommand(command, args, options) {
  return new Promise((resolve, reject) => {
    const child = spawn(command, args, {
      ...options,
      stdio: "inherit",
    });

    child.on("error", (error) => {
      reject(error);
    });

    child.on("close", (code) => {
      if (code === 0) {
        resolve();
        return;
      }

      reject(
        new Error(
          `${command} ${args.join(" ")} exited with code ${String(code)}`,
        ),
      );
    });
  });
}

main().catch((error) => {
  process.stderr.write(
    `${error instanceof Error ? error.message : String(error)}\n`,
  );
  process.exitCode = 1;
});
