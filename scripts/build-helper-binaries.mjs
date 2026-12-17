import { spawn } from "node:child_process";
import { mkdir } from "node:fs/promises";
import path from "node:path";
import { fileURLToPath } from "node:url";

const scriptDir = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(scriptDir, "..");
const helperDir = path.join(repoRoot, "go-helper");
const binariesDir = path.join(repoRoot, "binaries");
const binaryBaseName = "godeclsort";

const targets = [
  { dir: "darwin-arm64", goos: "darwin", goarch: "arm64", exeSuffix: "" },
  { dir: "darwin-x64", goos: "darwin", goarch: "amd64", exeSuffix: "" },
  { dir: "linux-arm64", goos: "linux", goarch: "arm64", exeSuffix: "" },
  { dir: "linux-x64", goos: "linux", goarch: "amd64", exeSuffix: "" },
  { dir: "win32-x64", goos: "windows", goarch: "amd64", exeSuffix: ".exe" },
];

async function main() {
  for (const target of targets) {
    const outputDir = path.join(binariesDir, target.dir);
    await mkdir(outputDir, { recursive: true });

    const outputPath = path.join(
      outputDir,
      `${binaryBaseName}${target.exeSuffix}`,
    );
    await runGoBuild(target.goos, target.goarch, outputPath);
  }
}

function runGoBuild(goos, goarch, outputPath) {
  return new Promise((resolve, reject) => {
    const env = {
      ...process.env,
      CGO_ENABLED: "0",
      GOOS: goos,
      GOARCH: goarch,
    };

    const child = spawn(
      "go",
      ["build", "-trimpath", "-o", outputPath, "./cmd/godeclsort"],
      {
        cwd: helperDir,
        env,
        stdio: ["ignore", "ignore", "pipe"],
      },
    );

    const stderrChunks = [];
    child.stderr.on("data", (chunk) => {
      stderrChunks.push(chunk);
    });

    child.on("error", (error) => {
      if (error.code === "ENOENT") {
        reject(new Error("Go toolchain is required to build bundled binaries"));
        return;
      }

      reject(error);
    });

    child.on("close", (code) => {
      if (code === 0) {
        resolve();
        return;
      }

      const stderr = Buffer.concat(stderrChunks).toString("utf8").trim();
      reject(new Error(stderr || `go build failed for ${goos}/${goarch}`));
    });
  });
}

main().catch((error) => {
  process.stderr.write(
    `${error instanceof Error ? error.message : String(error)}\n`,
  );
  process.exitCode = 1;
});
