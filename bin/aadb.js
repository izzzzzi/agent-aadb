#!/usr/bin/env node

/**
 * aadb — Android Debug Bridge CLI for LLM agents.
 * npm wrapper: finds the native Go binary and executes it.
 */

const { resolve } = require('path');
const { spawn } = require('child_process');

const binDir = __dirname;
const binName = process.platform === 'win32' ? 'aadb.exe' : 'aadb';
const binPath = resolve(binDir, binName);

// Try local binary first (dev/build mode)
const { existsSync } = require('fs');
if (!existsSync(binPath)) {
  // Fallback: try global install
  const globalPath = resolve(binDir, '..', 'node_modules', 'agent-aadb', 'bin', binName);
  if (existsSync(globalPath)) {
    spawn(globalPath, process.argv.slice(2), { stdio: 'inherit' });
  } else {
    console.error('aadb binary not found. Run `npm run postinstall` or install the Go binary manually.');
    process.exit(1);
  }
} else {
  spawn(binPath, process.argv.slice(2), { stdio: 'inherit' });
}
