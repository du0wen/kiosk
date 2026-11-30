import test from "node:test";
import assert from "node:assert/strict";
import crypto from "node:crypto";
import fs from "node:fs";
import http from "node:http";
import os from "node:os";
import path from "node:path";
import { execFile, execFileSync } from "node:child_process";
import { promisify } from "node:util";
import { fileURLToPath } from "node:url";

const execFileAsync = promisify(execFile);

import {
  resolveTarget,
  parseChecksums,
  verifyChecksum,
  installBinary,
} from "./lib/platform.js";

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(__dirname, "../../..");

function createTarGzWithExecutable(tmpDir, binaryName, scriptBody) {
  const stageDir = fs.mkdtempSync(path.join(tmpDir, "stage-"));
  const binPath = path.join(stageDir, binaryName);
  fs.writeFileSync(binPath, scriptBody, { mode: 0o755 });
  const archivePath = path.join(tmpDir, `${binaryName}.tar.gz`);
  execFileSync("tar", ["-czf", archivePath, "-C", stageDir, binaryName]);
  return fs.readFileSync(archivePath);
}

test("resolveTarget maps all 6 GoReleaser OS/Arch matrix combinations", () => {
  assert.deepEqual(resolveTarget("darwin", "arm64", "2.0.0"), {
    version: "2.0.0",
    tag: "v2.0.0",
    goos: "darwin",
    goarch: "arm64",
    ext: ".tar.gz",
    binaryName: "kiosk",
    assetName: "kiosk_2.0.0_darwin_arm64.tar.gz",
  });
  assert.deepEqual(resolveTarget("linux", "x64", "v2.0.0"), {
    version: "2.0.0",
    tag: "v2.0.0",
    goos: "linux",
    goarch: "amd64",
    ext: ".tar.gz",
    binaryName: "kiosk",
    assetName: "kiosk_2.0.0_linux_amd64.tar.gz",
  });
  assert.deepEqual(resolveTarget("win32", "x64", "2.0.0"), {
    version: "2.0.0",
    tag: "v2.0.0",
    goos: "windows",
    goarch: "amd64",
    ext: ".zip",
    binaryName: "kiosk.exe",
    assetName: "kiosk_2.0.0_windows_amd64.zip",
  });
  assert.throws(() => resolveTarget("freebsd", "x64", "2.0.0"), /Unsupported platform/);
});

test("parseChecksums and verifyChecksum enforce SHA-256 integrity", () => {
  const payload = Buffer.from("hello-kiosk-v2");
  const digest = crypto.createHash("sha256").update(payload).digest("hex");
  const checksumsTxt = `${digest}  kiosk_2.0.0_darwin_arm64.tar.gz\n`;
  const map = parseChecksums(checksumsTxt);
  assert.equal(map.get("kiosk_2.0.0_darwin_arm64.tar.gz"), digest);
  verifyChecksum(payload, digest, "kiosk_2.0.0_darwin_arm64.tar.gz");
  assert.throws(
    () => verifyChecksum(Buffer.from("tampered"), digest, "kiosk_2.0.0_darwin_arm64.tar.gz"),
    /SHA-256 mismatch/,
  );
});

test("installBinary and shell installer download, verify SHA-256, and install executable", async () => {
  const tmpDir = fs.mkdtempSync(path.join(os.tmpdir(), "kiosk-npm-test-"));
  const target = resolveTarget(process.platform, process.arch, "2.0.0");
  const archiveBytes = createTarGzWithExecutable(
    tmpDir,
    "kiosk",
    "#!/bin/sh\necho \"kiosk v2.0.0-mock $*\"\n",
  );
  const sha = crypto.createHash("sha256").update(archiveBytes).digest("hex");
  const checksums = `${sha}  ${target.assetName}\n`;

  const server = http.createServer((req, res) => {
    if (req.url === `/v2.0.0/${target.assetName}`) {
      res.writeHead(200, { "Content-Type": "application/gzip" });
      res.end(archiveBytes);
      return;
    }
    if (req.url === "/v2.0.0/checksums.txt") {
      res.writeHead(200, { "Content-Type": "text/plain" });
      res.end(checksums);
      return;
    }
    res.writeHead(404);
    res.end("not found");
  });

  await new Promise((resolve) => server.listen(0, "127.0.0.1", resolve));
  const port = server.address().port;
  const baseUrl = `http://127.0.0.1:${port}`;

  try {
    // 1. Test Node npm installer
    const vendorDir = path.join(tmpDir, "vendor");
    const installedPath = await installBinary({
      version: "2.0.0",
      baseUrl,
      destDir: vendorDir,
    });
    const out = execFileSync(installedPath, ["version"], { encoding: "utf8" }).trim();
    assert.equal(out, "kiosk v2.0.0-mock version");

    // 2. Test POSIX shell installer (scripts/kiosk-cli-installer.sh)
    const shellInstallDir = path.join(tmpDir, "shell-bin");
    const installerSh = path.join(repoRoot, "scripts", "kiosk-cli-installer.sh");
    await execFileAsync("sh", [installerSh], {
      env: {
        ...process.env,
        KIOSK_VERSION: "v2.0.0",
        KIOSK_RELEASE_BASE_URL: baseUrl,
        KIOSK_INSTALL_DIR: shellInstallDir,
      },
    });
    const shOut = execFileSync(path.join(shellInstallDir, "kiosk"), ["version"], {
      encoding: "utf8",
    }).trim();
    assert.equal(shOut, "kiosk v2.0.0-mock version");
  } finally {
    server.closeAllConnections?.();
    server.close();
    fs.rmSync(tmpDir, { recursive: true, force: true });
  }
});
