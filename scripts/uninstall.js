#!/usr/bin/env node
'use strict';

const fs = require('node:fs');
const path = require('node:path');

const nativeBin = path.join(__dirname, '..', 'native', process.platform === 'win32' ? 'aadb.exe' : 'aadb');

if (fs.existsSync(nativeBin)) {
  fs.rmSync(nativeBin);
  console.log(`[agent-aadb] Removed ${nativeBin}`);
}
