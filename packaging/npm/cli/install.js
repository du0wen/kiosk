#!/usr/bin/env node
"use strict";

const { installBinary } = require("./lib/platform");

if (process.env.KIOSK_SKIP_DOWNLOAD === "1") {
  process.exit(0);
}

installBinary().catch((err) => {
  console.error(`[@kioskai/cli] Failed to install native kiosk binary: ${err.message}`);
  console.error(
    "[@kioskai/cli] You can also install directly from https://github.com/du0wen/kiosk/releases",
  );
  process.exit(1);
});
