#!/usr/bin/env node

/**
 * preuninstall script for agent-aadb.
 */

const { existsSync, rmSync } = require('fs');
const { resolve } = require('path');

const binPaths = [
  resolve(__dirname, '..', 'bin', 'aadb'),
  resolve(__dirname, '..', 'bin', 'aadb.exe'),
];

for (const binPath of binPaths) {
  if (existsSync(binPath)) {
    rmSync(binPath);
    console.log(`[agent-aadb] Removed ${binPath}`);
  }
}
