#!/usr/bin/env node
"use strict";

const fs = require("node:fs");
const path = require("node:path");
const { spawnSync } = require("node:child_process");
const { resolveTarget, installBinary } = require("../lib/platform");
const pkg = require("../package.json");

async function main() {
  const target = resolveTarget(process.platform, process.arch, pkg.version);
  let binPath = path.join(__dirname, "..", "vendor", target.binaryName);
  if (!fs.existsSync(binPath)) {
    binPath = await installBinary();
  }

  const result = spawnSync(binPath, process.argv.slice(2), {
    stdio: "inherit",
    windowsHide: true,
  });
  if (result.error) {
    console.error(`kiosk: ${result.error.message}`);
    process.exit(1);
  }
  process.exit(result.status ?? 0);
}

main().catch((err) => {
  console.error(`kiosk: ${err.message}`);
  process.exit(1);
});
