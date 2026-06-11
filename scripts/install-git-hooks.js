'use strict';

const { execFileSync } = require('node:child_process');
const path = require('node:path');

const root = path.join(__dirname, '..');

try {
  execFileSync('git', ['config', 'core.hooksPath', '.githooks'], { cwd: root, stdio: 'inherit' });
  console.log('git hooks installed');
} catch (err) {
  console.error('Failed to install git hooks:', err.message);
  process.exit(1);
}
