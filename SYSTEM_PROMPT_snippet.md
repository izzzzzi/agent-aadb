## aadb ADB Workflow

Use `aadb` for ADB work so large device output stays out of the agent context.

### Agent Algorithm

```text
Need ADB access to an Android device?
  Connect to device:
    aadb connect --auto -n NAME
    aadb connect -s SERIAL -n NAME          # explicit serial
    aadb connect --wireless --addr IP:PORT  # wireless ADB

  Continue with returned sid:
    aadb observe -s SID --width 540
    aadb tap -s SID --ref @e1              # tap by ref
    aadb tap -s SID --text "Submit"        # tap by text
    aadb tap -s SID 540 960                # tap by coordinates
    aadb type -s SID --ref @i1 --text "hello"
    aadb key -s SID ENTER
    aadb scroll -s SID down --pages 3
    aadb open -s SID "https://example.com"

  App management:
    aadb app list -s SID
    aadb app launch -s SID com.example
    aadb app stop -s SID com.example

  Screen:
    aadb screen on -s SID
    aadb screen off -s SID
    aadb screen status -s SID
    aadb screen rotation -s SID portrait

  Shell commands:
    aadb session exec -s SID -- "dumpsys battery"
    aadb session read -s SID --seq 1 --limit 50
    aadb session exec -s SID --timeout 30 -- "pm list packages"

  Logcat:
    aadb logcat -s SID --tail 100
    aadb logcat -s SID --tag ActivityManager --level W

  File operations:
    aadb file list -s SID --path /sdcard
    aadb file push -s SID local.txt /sdcard/
    aadb file pull -s SID /sdcard/photo.jpg ./

  Port forwarding:
    aadb forward add -s SID tcp:8080 tcp:8080
    aadb forward list -s SID

  Device info:
    aadb device list
    aadb device info

  Cleanup:
    aadb session close -s SID
    aadb session gc --execute
```

### JSON Contract

`aadb connect` returns a session id and next commands:

```json
{"ok":true,"sid":"a1b2c3d4","session":"mydevice","device":{"serial":"...","model":"Pixel_8","api_level":35},"next_commands":{"exec":"aadb session exec -s a1b2c3d4 -- \"<command>\"","read":"aadb session read -s a1b2c3d4 --seq 1 --limit 50","observe":"aadb observe -s a1b2c3d4 --width 540","close":"aadb session close -s a1b2c3d4"}}
```

`aadb session exec` returns command metadata:

```json
{"ok":true,"rc":0,"seq":1,"stdout_lines":15,"stderr_lines":0,"sid":"a1b2c3d4","session":"mydevice"}
```

`aadb observe` returns element tree:

```json
{"ok":true,"sid":"a1b2c3d4","elements":[{"ref":"@e1","type":"button","text":"Submit","bounds":[420,800,480,840]}],"inputs":[{"ref":"@i1","type":"edittext","hint":"Email"}]}
```

Rules:

- Operational commands emit one JSON value by default.
- `session read --raw` prints only content.
- Remote non-zero status is a command result, not a transport failure.
- Secrets are only accepted through environment variables.
- Command text is not written to audit logs.
