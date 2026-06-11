#!/usr/bin/env node

/**
 * postinstall script for agent-aadb.
 * Downloads the platform-appropriate Go binary from GitHub Releases.
 * Mirrors the approach used by agent-assh, agent-aget, agent-asearch.
 */

const { existsSync, mkdirSync, chmodSync, writeFileSync, createWriteStream } = require('fs');
const { resolve, join } = require('path');
const { platform, arch } = require('os');
const https = require('https');
const { spawnSync } = require('child_process');

const PKG_VERSION = process.env.npm_package_version || '0.1.0';
const REPO = 'izzzzzi/agent-aadb';
const BIN_DIR = resolve(__dirname, '..', 'bin');

function getPlatformBinary() {
  const osMap = {
    darwin: 'darwin',
    linux: 'linux',
    win32: 'windows',
  };
  const archMap = {
    x64: 'amd64',
    arm64: 'arm64',
    arm: 'arm64',
  };
  const osName = osMap[platform()];
  const archName = archMap[arch()];
  if (!osName || !archName) {
    return null;
  }
  const ext = osName === 'windows' ? '.exe' : '';
  return `aadb-${osName}-${archName}${ext}`;
}

function download(url, dest) {
  return new Promise((resolve, reject) => {
    const file = createWriteStream(dest, { mode: 0o755 });
    https.get(url, (response) => {
      if (response.statusCode === 302 || response.statusCode === 301) {
        file.close();
        download(response.headers.location, dest).then(resolve).catch(reject);
        return;
      }
      if (response.statusCode !== 200) {
        file.close();
        reject(new Error(`HTTP ${response.statusCode}: ${response.statusMessage}`));
        return;
      }
      response.pipe(file);
      file.on('finish', () => {
        file.close();
        chmodSync(dest, 0o755);
        resolve();
      });
    }).on('error', (err) => {
      file.close();
      reject(err);
    });
  });
}

async function main() {
  const binaryName = getPlatformBinary();
  if (!binaryName) {
    console.warn(`[agent-aadb] Unsupported platform: ${platform()} ${arch()}. Skipping binary download.`);
    console.warn(`[agent-aadb] Build from source: git clone https://github.com/${REPO}.git && cd agent-aadb && go build -o aadb ./cmd/aadb`);
    return;
  }

  const destPath = join(BIN_DIR, platform() === 'win32' ? 'aadb.exe' : 'aadb');

  // If binary already exists, skip
  if (existsSync(destPath)) {
    console.log(`[agent-aadb] Binary already exists at ${destPath}`);
    return;
  }

  // Try local binary first (source build)
  const localBin = resolve(__dirname, '..', 'aadb');
  if (existsSync(localBin)) {
    console.log(`[agent-aadb] Using local binary at ${localBin}`);
    writeFileSync(join(BIN_DIR, 'aadb'), ''); // placeholder, will be replaced
    return;
  }

  // Download from GitHub Releases
  const url = `https://github.com/${REPO}/releases/download/v${PKG_VERSION}/${binaryName}`;
  console.log(`[agent-aadb] Downloading aadb ${PKG_VERSION} for ${platform()} ${arch()}...`);

  if (!existsSync(BIN_DIR)) {
    mkdirSync(BIN_DIR, { recursive: true });
  }

  try {
    await download(url, destPath);
    console.log(`[agent-aadb] Installed aadb to ${destPath}`);
  } catch (err) {
    console.warn(`[agent-aadb] Failed to download binary: ${err.message}`);
    console.warn(`[agent-aadb] Build from source: cd agent-aadb && go build -o aadb ./cmd/aadb`);
  }
}

main().catch((err) => {
  console.error(`[agent-aadb] Install failed: ${err.message}`);
  process.exit(0); // Non-fatal: don't break npm install
});
