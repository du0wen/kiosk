"use strict";

const crypto = require("node:crypto");
const fs = require("node:fs");
const http = require("node:http");
const https = require("node:https");
const os = require("node:os");
const path = require("node:path");
const { execFileSync } = require("node:child_process");

const DEFAULT_RELEASE_BASE_URL = "https://github.com/du0wen/kiosk/releases/download";

function resolveTarget(platform, arch, rawVersion) {
  const version = String(rawVersion || "").replace(/^v/, "").trim();
  if (!version) {
    throw new Error("Missing @kioskai/cli package version");
  }

  let goos;
  let ext = ".tar.gz";
  let binaryName = "kiosk";
  if (platform === "darwin") {
    goos = "darwin";
  } else if (platform === "linux") {
    goos = "linux";
  } else if (platform === "win32") {
    goos = "windows";
    ext = ".zip";
    binaryName = "kiosk.exe";
  } else {
    throw new Error(`Unsupported platform: ${platform}/${arch}`);
  }

  let goarch;
  if (arch === "x64") {
    goarch = "amd64";
  } else if (arch === "arm64") {
    goarch = "arm64";
  } else {
    throw new Error(`Unsupported architecture: ${platform}/${arch}`);
  }

  const tag = `v${version}`;
  const assetName = `kiosk_${version}_${goos}_${goarch}${ext}`;
  return { version, tag, goos, goarch, ext, binaryName, assetName };
}

function parseChecksums(text) {
  const map = new Map();
  for (const rawLine of String(text || "").split(/\r?\n/)) {
    const line = rawLine.trim();
    if (!line || line.startsWith("#")) continue;
    const match = line.match(/^([a-fA-F0-9]{64})\s+\*?(.+)$/);
    if (match) {
      map.set(match[2].trim(), match[1].toLowerCase());
    }
  }
  return map;
}

function verifyChecksum(buffer, expectedHex, assetName) {
  if (!expectedHex) {
    throw new Error(`Missing SHA-256 entry for ${assetName} in checksums.txt`);
  }
  const actual = crypto.createHash("sha256").update(buffer).digest("hex");
  if (actual !== expectedHex.toLowerCase()) {
    throw new Error(
      `SHA-256 mismatch for ${assetName}: expected ${expectedHex.toLowerCase()}, got ${actual}`,
    );
  }
}

function fetchBuffer(url, redirectsLeft = 6) {
  return new Promise((resolve, reject) => {
    const client = url.startsWith("https:") ? https : http;
    const req = client.get(
      url,
      { headers: { "User-Agent": "@kioskai/cli-installer" } },
      (res) => {
        const status = res.statusCode || 0;
        if (
          status >= 300 &&
          status < 400 &&
          res.headers.location &&
          redirectsLeft > 0
        ) {
          res.resume();
          const nextUrl = new URL(res.headers.location, url).toString();
          resolve(fetchBuffer(nextUrl, redirectsLeft - 1));
          return;
        }
        if (status !== 200) {
          res.resume();
          reject(new Error(`HTTP ${status} while downloading ${url}`));
          return;
        }
        const chunks = [];
        res.on("data", (c) => chunks.push(c));
        res.on("end", () => resolve(Buffer.concat(chunks)));
      },
    );
    req.on("error", reject);
  });
}

function extractArchive(archivePath, extractDir, ext) {
  if (ext === ".tar.gz") {
    execFileSync("tar", ["-xzf", archivePath, "-C", extractDir]);
    return;
  }
  if (process.platform === "win32") {
    execFileSync("powershell.exe", [
      "-NoProfile",
      "-NonInteractive",
      "-Command",
      `Expand-Archive -LiteralPath '${archivePath.replace(/'/g, "''")}' -DestinationPath '${extractDir.replace(/'/g, "''")}' -Force`,
    ]);
    return;
  }
  execFileSync("unzip", ["-q", archivePath, "-d", extractDir]);
}

async function installBinary(options = {}) {
  const pkg = require("../package.json");
  const version = options.version || pkg.version;
  const baseUrl = (
    options.baseUrl ||
    process.env.KIOSK_RELEASE_BASE_URL ||
    DEFAULT_RELEASE_BASE_URL
  ).replace(/\/+$/, "");
  const destDir = options.destDir || path.join(__dirname, "..", "vendor");
  const target = resolveTarget(
    options.platform || process.platform,
    options.arch || process.arch,
    version,
  );

  const archiveUrl = `${baseUrl}/${target.tag}/${target.assetName}`;
  const checksumsUrl = `${baseUrl}/${target.tag}/checksums.txt`;

  const [checksumsBuf, archiveBuf] = await Promise.all([
    fetchBuffer(checksumsUrl),
    fetchBuffer(archiveUrl),
  ]);

  const checksums = parseChecksums(checksumsBuf.toString("utf8"));
  verifyChecksum(archiveBuf, checksums.get(target.assetName), target.assetName);

  const tmpDir = fs.mkdtempSync(path.join(os.tmpdir(), "kiosk-cli-"));
  try {
    const archivePath = path.join(tmpDir, target.assetName);
    const unpackDir = path.join(tmpDir, "unpack");
    fs.mkdirSync(unpackDir, { recursive: true });
    fs.writeFileSync(archivePath, archiveBuf);
    extractArchive(archivePath, unpackDir, target.ext);

    const extractedBin = path.join(unpackDir, target.binaryName);
    if (!fs.existsSync(extractedBin)) {
      throw new Error(`Archive ${target.assetName} did not contain ${target.binaryName}`);
    }

    fs.mkdirSync(destDir, { recursive: true });
    const finalBin = path.join(destDir, target.binaryName);
    fs.copyFileSync(extractedBin, finalBin);
    if (process.platform !== "win32") {
      fs.chmodSync(finalBin, 0o755);
    }
    return finalBin;
  } finally {
    fs.rmSync(tmpDir, { recursive: true, force: true });
  }
}

module.exports = {
  resolveTarget,
  parseChecksums,
  verifyChecksum,
  installBinary,
};
