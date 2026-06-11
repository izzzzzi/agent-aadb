# agent-aadb

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

**aadb** — Android Debug Bridge CLI для LLM-агентов. Единый Go бинарник, session-based workflow, JSON-first контракт, token-экономичный вывод.

Входит в семейство agent-* (agent-assh, agent-aget, agent-asearch).

## Быстрый старт

```bash
go build -o aadb ./cmd/aadb

# Подключиться к устройству
./aadb connect --auto -n myphone

# Понять что на экране
./aadb observe -s SID --width 540

# Взаимодействие
./aadb tap -s SID --ref @e1
./aadb type -s SID --text "hello"

# Закрыть сессию
./aadb session close -s SID
```

## Архитектура

```
aadb connect --auto     → USB bootstrap → device info → sid + next_commands
aadb observe -s SID     → screenshot + UI tree → refs (@e1, @i1)
aadb tap/type/key       → взаимодействие по ref или координатам
aadb session exec/read  → shell команды с пагинированным выводом
aadb session close      → cleanup
```

## Команды

- `connect` — bootstrap сессии (USB, wireless, auto)
- `observe` — скриншот + UI tree с refs
- `tap` — тап по ref/text/координатам
- `type` — ввод текста
- `key` — клавиши (HOME, BACK, ENTER...)
- `swipe` / `scroll` — свайпы и скролл
- `open` — deep link / URL
- `app` — управление приложениями
- `screen` — управление экраном
- `shell` — raw adb shell команды
- `logcat` — чтение логов
- `file` — push/pull файлов
- `device` — список/info устройств
- `forward` — port forwarding
- `profile` — device profiles
- `session` — управление сессиями
- `doctor` — проверка окружения

## Структура проекта

```
cmd/aadb/main.go       — точка входа
internal/cli/          — cobra команды
internal/device/       — ADB wrapper
internal/ui/           — парсинг UI hierarchy → refs
internal/session/      — управление сессиями
internal/response/     — JSON контракт
internal/state/        — локальное состояние
internal/ids/          — генерация session id
internal/input/        — key codes
internal/screenshot/   — screenshot helpers
internal/profile/      — device profiles
internal/doctor/       — проверка окружения
internal/audit/        — audit логгинг
internal/agenthelp/    — JSON help для агентов
```

## Зависимости

Только `github.com/spf13/cobra` (и его pflag).

## Лицензия

MIT
