# agent-aadb

[![CI](https://github.com/izzzzzi/agent-aadb/actions/workflows/ci.yml/badge.svg)](https://github.com/izzzzzi/agent-aadb/actions/workflows/ci.yml)
[![GitHub Release](https://img.shields.io/github/v/release/izzzzzi/agent-aadb)](https://github.com/izzzzzi/agent-aadb/releases)
[![npm](https://img.shields.io/npm/v/agent-aadb)](https://www.npmjs.com/package/agent-aadb)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

Language: Russian | [English](README.en.md)

ADB tool for LLM agents.

`aadb` prepares ADB access to an Android device, opens a persistent session, and keeps large output out of the agent's context. Commands first return compact JSON metadata; the agent reads only the needed lines.

## Quick Start

```bash
npm i -g agent-aadb

# Connect to the first available device
aadb connect -s emulator-5554 -n mydevice
```

If only one device is connected, serial can be omitted:

```bash
aadb connect --auto -n myphone
```

`connect` returns a session id and `next_commands`:

```json
{
  "ok": true,
  "sid": "a1b2c3d4",
  "session": "mydevice",
  "device": {
    "serial": "emulator-5554",
    "model": "sdk_gphone64_arm64",
    "api_level": 35
  },
  "next_commands": {
    "exec": "aadb session exec -s a1b2c3d4 -- \"<command>\"",
    "read": "aadb session read -s a1b2c3d4 --seq 1 --limit 50",
    "observe": "aadb observe -s a1b2c3d4 --width 540",
    "close": "aadb session close -s a1b2c3d4"
  }
}
```

Continue working via the session API:

```bash
aadb observe -s a1b2c3d4 --width 540
aadb tap -s a1b2c3d4 --ref @e1
aadb type -s a1b2c3d4 --text "hello"
aadb session exec -s a1b2c3d4 -- "dumpsys battery"
aadb session read -s a1b2c3d4 --seq 1 --limit 50
aadb session close -s a1b2c3d4
```

## What connect does

`aadb connect`:

- detects the connected Android device (USB or emulator);
- verifies availability via `adb get-state`;
- collects device information (model, Android version, API level, battery, screen);
- creates a local session registry entry;
- returns `sid`, `device`, and `next_commands`.

## Commands

- `aadb connect`: bootstrap and open a session.
- `aadb connect --wireless --addr IP:PORT`: wireless connection.
- `aadb observe`: screenshot + UI element tree with refs (@e1, @i1).
- `aadb tap`: tap by ref, text, or coordinates.
- `aadb type`: type text into a field.
- `aadb key`: key events (HOME, BACK, ENTER, VOLUME_UP...).
- `aadb swipe`: swipe between two points.
- `aadb scroll`: smart scroll with auto-calculated coordinates.
- `aadb open`: open URL / deep link.
- `aadb app list|launch|stop|install|uninstall`: app management.
- `aadb screen on|off|status|rotation|screenshot`: screen management.
- `aadb session exec|read|close|list|gc`: persistent workflow.
- `aadb shell`: raw ADB shell commands.
- `aadb logcat`: log reading.
- `aadb file list|push|pull`: file operations.
- `aadb device list|info`: device management.
- `aadb forward add|list|remove`: port forwarding.
- `aadb profile list|show|create|delete`: device profiles.
- `aadb doctor`: environment check (adb, devices).
- `aadb version`: version metadata.

## Token Economy

First check metadata, then read targeted windows:

```bash
aadb session exec -s SID -- "dumpsys battery"
aadb session read -s SID --seq 1 --limit 50
aadb session read -s SID --seq 1 --stream stderr --limit 50
```

Use `--raw` only for pipes or exact output:

```bash
aadb session read -s SID --seq 1 --raw
```

## Agent CLI Examples

Paste this into Codex, Claude Code, OpenCode, or other terminal agents before an ADB task:

```text
Use `aadb` for ADB tasks.

First connect to the device:
aadb connect --auto -n work

Save the returned sid. To understand the screen:
aadb observe -s SID --width 540

Use refs from observe (@e1 — elements, @i1 — inputs):
aadb tap -s SID --ref @e1
aadb type -s SID --ref @i1 --text "hello"
aadb key -s SID ENTER

For shell commands:
aadb session exec -s SID -- "dumpsys battery"
aadb session read -s SID --seq 1 --limit 50

Always close the session:
aadb session close -s SID
```

Short versions for popular CLIs:

```text
Codex: Use `aadb` for all ADB access. Start with `aadb connect --auto -n NAME`; save the sid; use observe to understand the screen; tap/type for interaction; always close the session.
```

```text
Claude Code: Install/run `aadb` before ADB work. Use `aadb connect`, then observe, tap/type by refs, session exec/read for shell. Close session after.
```

```text
OpenCode: Use `aadb connect` for bootstrap, observe for UI tree, tap/type by refs. Don't mix sids across sessions. Run `aadb doctor` to verify.
```

## Safety

- Secrets only through env vars. No `--password` flag.
- Password values are not written to audit logs.
- Command text is hashed in audit logs.
- Sessions are isolated by SID.

## Advantages

- One command does bootstrap + device info + session.
- Large output stays out of agent context until explicitly read.
- Persistent sessions preserve sequence numbers between commands.
- Stable JSON responses for agent parsing.
- Snapshot refs (@e1, @i1) for precise targeting.
- Unified session-based workflow like assh, aget, asearch.

## Limitations

- Requires ADB installed (`adb` on PATH).
- UI tree via `uiautomator` may not work on Android < 4.3.
- `monitor` and `audio capture` from adb-claw not yet implemented.
- Interactive unlock patterns not supported in v1.

## Manual install

`npm i -g agent-aadb` installs a wrapper that downloads the Go binary from GitHub Releases. Archives can be downloaded manually:

```text
https://github.com/izzzzzi/agent-aadb/releases
```

Or build from source:

```bash
git clone https://github.com/izzzzzi/agent-aadb
cd agent-aadb
go build -o aadb ./cmd/aadb
```
