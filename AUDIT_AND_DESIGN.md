# Полный аудит agent-* семейства и дизайн aadb

## Часть 1: Аудит agent-assh

### Общая информация
- **Репозиторий**: https://github.com/izzzzzi/agent-assh
- **Назначение**: SSH-инструмент для LLM-агентов
- **Язык**: Go 1.22
- **CLI фреймворк**: Cobra
- **Распространение**: npm wrapper → Go бинарник из GitHub Releases
- **Зависимости**: Только Cobra (минималистично)

### Архитектура
```
assh connect/host → SSH bootstrap → tmux сессия → sid + next_commands
                                                          ↓
                                           session exec → seq + stdout_lines/stderr_lines
                                           session read → paginated output (offset/limit)
                                           session close → cleanup
```

### Ключевые особенности
1. **Bootstrap в одной команде**: первый SSH вход, генерация ключа, установка tmux, cleanup
2. **Persistent tmux-сессии**: сохраняют рабочую директорию и окружение
3. **ControlMaster pooling**: мультиплексирование SSH-соединений
4. **Safety classifier**: блокировка деструктивных команд (rm -rf и т.д.)
5. **Audit logging**: SHA256 хеши команд, без паролей в логах
6. **Read-only DB queries**: MySQL/PostgreSQL через tmux
7. **Fleet exec**: параллельное выполнение на нескольких хостах
8. **Port forwarding**: локальный/remote/динамический

### JSON контракт
```json
// Успех
{"ok":true, "sid":"a1b2c3d4", "session":"deploy", "rc":0, "stdout_lines":42, "stderr_lines":0}

// Ошибка
{"ok":false, "error":"invalid_args", "message":"command required", "hint":"run assh --help"}

// Session exec
{"ok":true, "rc":0, "seq":1, "stdout_lines":15, "stderr_lines":0, "sid":"abc123", "session":"deploy"}
```

### Структура кода
```
cmd/assh/main.go         — точка входа
internal/cli/            — cobra команды
internal/session/        — управление сессиями
internal/transport/      — SSH/SCP транспорт
internal/safety/         — классификатор безопасности команд
internal/response/       — JSON ответы
internal/state/          — локальное состояние (директории, вывод)
internal/ids/            — генерация session id
internal/forward/        — port forwarding
internal/bootstrap/      — bootstrap сервера
internal/remote/         — remote shell helpers
internal/audit/          — аудит логгинг
internal/capabilities/   — проверка возможностей сервера
```

### Плюсы
- Минималистичные зависимости (только Cobra)
- Token-эффективный дизайн
- Надёжная безопасность (без паролей в аргументах)
- JSON-first для парсинга агентами
- Session-based workflow с next_commands

### Ограничения
- Только Unix-like remote hosts (tmux)
- Не поддерживает интерактивные password prompts
- Не работает с Windows-хостами

---

## Часть 2: Аудит agent-aget

### Общая информация
- **Репозиторий**: https://github.com/izzzzzi/agent-aget
- **Назначение**: Браузерный CLI для LLM-агентов
- **Язык**: Go 1.22+
- **CLI фреймворк**: Cobra
- **Распространение**: npm wrapper → Go бинарник
- **Зависимости**: Cobra, chromedp, cdproto

### Архитектура
```
aget open URL → CloakBrowser (stealth Chromium) → CDP сессия → sid + next_commands
                                                          ↓
                                page snapshot → refs (@e1, @i1)
                                page click/fill/select/check — по ref или selector
                                page read/get/is — чтение состояния
                                page screenshot — визуальный снимок
```

### Ключевые особенности
1. **Stealth Chromium**: CloakBrowser проходит 30/30 bot detection тестов
2. **Snapshot refs**: `@e1` (кликабельные), `@i1` (вводимые) — стабильные handle'ы
3. **Force click**: CDP mouse-события для jQuery/React компонентов
4. **Профили**: именованные persistent cookies директории
5. **Device emulation**: mobile/tablet — viewport + UA + touch
6. **Batch команды**: JSON массив шагов через stdin
7. **Обработка диалогов**: alert/confirm/prompt
8. **Upload файлов**: через input[type=file]

### JSON контракт
```json
// Успех open
{"ok":true, "sid":"a1b2", "session":"example", "next_commands":{...}}

// Snapshot
{"ok":true, "refs":{"elements":[{"ref":"@e1","tag":"button",...}],"inputs":[{"ref":"@i1","tag":"input",...}]}}

// Ошибка
{"ok":false, "code":"invalid_args", "message":"...", "details":{"hint":"..."}}
```

### Плюсы
- Snapshot refs — умный способ адресации элементов
- Stealth browser — не детектится как бот
- Профили для авторизованных сессий
- Batch для многошаговых сценариев

### Ограничения
- Зависит от chromedp (CGO-free, но额外的 зависимость)
- CloakBrowser может не обновляться
- Нет поддержки расширений браузера

---

## Часть 3: Аудит agent-asearch

### Общая информация
- **Репозиторий**: https://github.com/izzzzzi/agent-asearch
- **Назначение**: Поисковый CLI для LLM-агентов (18 источников)
- **Язык**: Go 1.24
- **CLI фреймворк**: Cobra
- **Распространение**: npm wrapper → Go бинарник
- **Зависимости**: Только Cobra

### Архитектура
```
asearch open --query Q --source SRC → parallel backends → dedup → cross-ref → sid + total + next_commands
                                                                                ↓
                                        results read — paginated (seq/limit)
                                        results filter — по источнику
                                        session close — cleanup
```

### Поисковые бэкенды
| Source | Статус | Требования |
|--------|--------|------------|
| web | ✅ Zero-config | DuckDuckGo → Wikipedia → Bing |
| hn | ✅ Zero-config | Algolia HN Search API |
| reddit | ✅ Куки | Netscape cookies file |
| github | ✅ gh CLI | GitHub CLI |
| code | ✅ gh CLI | GitHub code search |
| youtube | ✅ Куки | YouTube cookies |
| twitter | ✅ Встроен | Guest API / Bearer Token |
| searxng | 🐳 Docker | Self-hosted |
| tavily | 🔑 API key | Бесплатный tier |
| exa | 🔑 API key | Бесплатный tier |
| brave | 🔑 API key | 2000/мес бесплатно |
| serper | 🔑 API key | 2500/мес бесплатно |
| И ещё 7 | 🔑 API key | |

### Ключевые особенности
1. **18 бэкендов** в одном бинарнике
2. **Zero-config поиск**: DDG + Wikipedia + Bing без ключей
3. **Parallel execution**: все бэкенды запускаются одновременно
4. **Deduplication**: по нормализованному URL
5. **Cross-referencing**: группировка результатов по сущностям
6. **Auto-fallback**: web пробует провайдеров по порядку

### JSON контракт
```json
// Успех open
{"ok":true, "sid":"a1b2", "session":"query-name", "query":"...", "sources":["web","hn"], "total":42, "next_commands":{...}}

// Результаты
{"ok":true, "results":[...], "total":42, "has_more":true}

// Ошибка
{"ok":false, "code":"invalid_args", "message":"...", "hint":"..."}
```

### Плюсы
- Максимальное покрытие источников в одной команде
- Token-экономичный пагинированный вывод
- Zero-config для 5+ источников
- Cross-ref связывает результаты между источниками

### Ограничения
- Web без API-ключа показывает инструкцию, а не результаты
- Reddit может рейт-лимитить без кук
- Не индексирует результаты — только поиск в реальном времени

---

## Часть 4: Общие паттерны семейства agent-*

### 1. Go Single Binary
Все три проекта — один Go бинарник с минимальными зависимостями (Cobra).

### 2. Session-based Workflow
```
command → sid + next_commands → paginated read → close
```
Агент получает `sid` и `next_commands`, что направляет его к следующему шагу.

### 3. Token Economy
- Сначала метаданные (stdout_lines, total)
- Потом пагинированное чтение (seq, offset, limit)
- `--raw` только для пайпов

### 4. JSON Contract
```json
// Успех
{"ok":true, ...data...}

// Ошибка
{"ok":false, "code":"error_code", "message":"human message", "hint":"action hint"}
```

### 5. State Management
Локальные JSON-файлы в `~/.toolname/` или `~/.local/state/toolname/`

### 6. Agent Help System
- `AGENT_INSTRUCTIONS.md` — инструкция для агента
- `SYSTEM_PROMPT_snippet.md` — сниппет для system prompt
- `tool prompt` — компактная JSON-инструкция
- `tool --help` — JSON-карта команд (а не human help)

### 7. Distribution
npm package → postinstall скрипт скачивает Go бинарник из GitHub Releases

### 8. ID Generation
Крипто-стойкие 8-байтовые hex идентификаторы (16 символов)

### 9. Naming Convention
`agent-{tool}` — npm package name
`{tool}` — CLI command name

---

## Часть 5: Анализ существующих ADB инструментов

### 1. adb-claw (Go) — llm-net/adb-claw
- **30+ команд**, structured JSON I/O
- **Superpowers**: live stream мониторинг (accessibility framework), system audio capture
- Smart element targeting (index, text, resource-id)
- App profiles для популярных приложений
- ✅ Go бинарник
- ❌ Нет session workflow (нет next_commands)
- ❌ Нет token-экономичного пагинированного чтения

### 2. adbx-cli (TypeScript/Bun) — joehaddad2000/adbx-cli
- Semantic CLI wrapper вокруг ADB
- Element text-based tapping
- Actionable errors (показывает что ЕСТЬ на экране)
- ✅ Claude Code plugin
- ❌ Node.js/Bun зависимость
- ❌ Ограниченный набор команд

### 3. agent-droid-bridge (Python) — neverlow512/agent-droid-bridge
- MCP сервер, 14+ tools
- Security modes (restricted/unrestricted)
- Session recorder
- ✅ MCP совместимость
- ❌ Только MCP (не standalone CLI)
- ❌ Python зависимость

### 4. android-emu-agent (Python) — alehkot/android-emu-agent
- CLI + daemon архитектура
- Framework-aware snapshots (Compose, Litho)
- Ref healing (`^a1` handles)
- Agent skills included
- ✅ Snapshot refs (как aget)
- ❌ Python + daemon + JDK
- ❌ Сложный setup

### 5. adb-tui (Go) — alanisme/adb-tui
- TUI + MCP server + CLI
- 120+ MCP tools
- Полное ADB покрытие
- ✅ Go бинарник
- ❌ Нет session workflow
- ❌ Общего назначения, не agent-first

### Главный Gap
Ни один инструмент НЕ сочетает:
1. ✅ Go single binary (минимальные зависимости)
2. ✅ Session-based workflow (sid + next_commands)
3. ✅ Token-экономичный вывод (metadata first, paginated)
4. ✅ Agent-first JSON контракт
5. ✅ Device bootstrap (как assh connect)
6. ✅ Snapshot refs (как aget)
7. ✅ Zero-config core
8. ✅ Единый паттерн с assh/aget/asearch

---

## Часть 6: Дизайн aadb

### Концепция
**aadb** — Android Debug Bridge CLI для LLM-агентов. 
Полностью вписывается в семейство agent-* (assh, aget, asearch).
Единый Go бинарник, session-based workflow, JSON-first.

### Название
- **CLI**: `aadb` (agent adb)
- **npm**: `agent-aadb`
- **Репозиторий**: `izzzzzi/agent-aadb`

### Архитектура
```
aadb connect          → USB debug → authorization → device info → sid + next_commands
aadb connect-wireless → TCP/IP pairing → persistent connection → sid + next_commands

aadb session exec     → adb shell command → seq + stdout_lines/stderr_lines
aadb session read     → paginated output (offset/limit/stream)
aadb session close    → cleanup

aadb observe          → screenshot + UI tree (параллельно) → refs (@e1, @i1, @t1)
aadb tap              → по ref, text, или координатам
aadb type             → текстовый ввод
aadb key              → key events (HOME, BACK, ENTER, VOLUME_UP...)
aadb swipe            → свайп
aadb scroll           → умный скролл (авто-расчёт координат)
aadb open             → deep link / URI (обход CJK лимитов)
aadb app              → список/запуск/остановка/очистка
aadb file             → push/pull
aadb screen           → on/off/unlock/rotation/screenshot
aadb logcat           → чтение логов с пагинацией
aadb device           → список/info
aadb doctor           → проверка adb и устройства
aadb forward          → port forwarding
aadb profile          → device profiles (persistent state)
```

### Session Workflow
```
# Bootstrap
aadb connect -s emulator-5554 -n mydevice
→ {"ok":true, "sid":"a1b2", "session":"mydevice", "device":"emulator-5554",
   "product":"sdk_gphone64_arm64", "api_level":35,
   "next_commands":{
     "exec":   "aadb session exec -s a1b2 -- shell command",
     "read":   "aadb session read -s a1b2 --seq 1 --limit 50",
     "observe":"aadb observe -s a1b2",
     "close":  "aadb session close -s a1b2"
   }}

# Observe (screenshot + UI tree)
aadb observe -s a1b2 --width 540
→ {"ok":true, "sid":"a1b2", "screenshot":"base64...", "width":540,
   "elements":[
     {"ref":"@e1","type":"button","text":"Sign in","bounds":[100,200,300,250],"clickable":true},
     {"ref":"@i1","type":"edittext","hint":"Email","bounds":[...],"focusable":true}
   ],
   "context":{"package":"com.example","activity":".MainActivity","orientation":"PORTRAIT"}}

# Action by ref
aadb session exec -s a1b2 -- aadb tap --ref @e1
→ {"ok":true, "rc":0, "seq":2, "stdout_lines":0, "stderr_lines":0}

# Paginated output read
aadb session read -s a1b2 --seq 1 --stream stdout --offset 0 --limit 50
→ {"ok":true, "content":"...", "total_lines":120, "has_more":true}

# Smart scroll
aadb session exec -s a1b2 -- aadb scroll down --pages 3
→ {"ok":true, "rc":0, "seq":3, ...}

# Close
aadb session close -s a1b2
→ {"ok":true, "sid":"a1b2", "session":"mydevice"}
```

### One-Off Commands (без сессии)
```bash
# Быстрая одноразовая команда
aadb exec -s emulator-5554 -- "dumpsys battery"
→ {"ok":true, "output_id":"xyz789", "stdout_lines":15, "stderr_lines":0}

# Потом пагинированное чтение
aadb read --id xyz789 --limit 50
aadb read --id xyz789 --raw | grep "level"
```

### JSON Контракт

**Успех (сессия)**
```json
{"ok":true, "sid":"a1b2c3d4", "session":"myphone", "device":"RF8NA1...",
 "product":"Pixel_8", "api_level":35,
 "next_commands":{
   "exec":"aadb session exec -s a1b2c3d4 -- <command>",
   "read":"aadb session read -s a1b2c3d4 --seq 1 --limit 50",
   "observe":"aadb observe -s a1b2c3d4",
   "close":"aadb session close -s a1b2c3d4"
 }}
```

**Успех (exec)**
```json
{"ok":true, "rc":0, "seq":1, "stdout_lines":15, "stderr_lines":0, "sid":"a1b2", "session":"myphone"}
```

**Успех (observe)**
```json
{"ok":true, "sid":"a1b2",
 "screenshot":"base64...",
 "width":540,
 "elements":[
   {"ref":"@e1","type":"button","text":"Submit","bounds":[420,800,480,840],"clickable":true},
   {"ref":"@i1","type":"edittext","hint":"Username","bounds":[100,200,500,250],"focusable":true}
 ],
 "context":{"package":"com.app","activity":".LoginActivity","orientation":"PORTRAIT"}}
```

**Ошибка**
```json
{"ok":false, "code":"device_not_found", "message":"no device connected",
 "hint":"connect a device via USB or start an emulator"}
```

### Структура Go проекта
```
cmd/aadb/main.go
internal/cli/
  root.go           — cobra root + agent help
  connect.go        — aadb connect (bootstrap)
  connect_wireless.go — aadb connect-wireless (TCP/IP pairing)
  session.go        — session exec/read/close/list/gc
  observe.go        — screenshot + UI tree snapshot
  exec.go           — one-off exec
  read.go           — one-off read
  tap.go            — tap/type/key
  swipe.go          — swipe/scroll
  open.go           — deep link open
  app.go            — app lifecycle
  file.go           — file transfer
  screen.go         — screen control
  logcat.go         — logcat
  device.go         — device info
  forward.go        — port forwarding
  profile.go        — device profiles
  doctor.go         — env check
  version.go        — version
internal/response/  — JSON envelope (ok/error)
internal/state/     — state directories + session storage
internal/ids/       — session ID generation
internal/device/    — ADB wrapper (exec, shell, parse)
internal/session/   — session registry
internal/ui/        — UI tree parser (XML → refs)
internal/screenshot/ — screenshot capture + base64 encode
internal/input/     — input helpers (tap coords, swipe, text)
internal/transport/ — ADB transport layer
internal/profile/   — device profiles
internal/doctor/    — environment check
internal/audit/     — audit logging
internal/agenthelp/ — JSON help for agents
```

### Команды (детально)

#### bootstrap
```bash
aadb connect -s SERIAL -n NAME
aadb connect-wireless --pair IP:PORT -n NAME
aadb connect --auto  # авто-выбор первого подключенного
```

#### observe
```bash
aadb observe -s SID                        # screenshot + UI tree (refs @e1, @i1)
aadb observe -s SID --width 540            # resize screenshot
aadb observe -s SID --full                 # полный UI tree без сокращений
aadb observe -s SID --raw                  # raw XML dump
```

#### tap
```bash
aadb tap -s SID --ref @e1
aadb tap -s SID --text "Submit"
aadb tap -s SID --selector "//Button[@text='OK']"
aadb tap -s SID 540 960                    # координаты
aadb tap -s SID --ref @e1 --long           # long press
aadb tap -s SID --ref @e1 --count 2        # double tap
```

#### type / input
```bash
aadb type -s SID --text "hello world"
aadb type -s SID --ref @i1 --text "user@example.com"
aadb key -s SID HOME|BACK|ENTER|DEL|TAB
aadb clear -s SID --ref @i1                # очистить поле
```

#### swipe / scroll
```bash
aadb swipe -s SID 100 200 300 400
aadb swipe -s SID 100 200 300 400 --duration 500
aadb scroll -s SID down --pages 3
aadb scroll -s SID up --distance 500
aadb scroll -s SID down --ref @e1          # скролл внутри элемента
```

#### open (deep link)
```bash
aadb open -s SID "https://example.com"
aadb open -s SID "intent://... #Intent;..."
aadb open -s SID "market://details?id=com.app"
```

#### app management
```bash
aadb app list -s SID                       # список установленных
aadb app list -s SID --all                 # системные тоже
aadb app info -s SID com.example          # информация о пакете
aadb app launch -s SID com.example        # запустить
aadb app stop -s SID com.example          # force-stop
aadb app clear -s SID com.example         # clear data
aadb app install -s SID path/to/app.apk   # установить APK
aadb app uninstall -s SID com.example     # удалить
```

#### screen
```bash
aadb screen on -s SID
aadb screen off -s SID
aadb screen unlock -s SID                 # swipe to unlock
aadb screen unlock -s SID --pin 1234      # PIN unlock
aadb screen rotation -s SID               # текущая ориентация
aadb screen rotation -s SID portrait|landscape
aadb screenshot -s SID                    # base64 JSON
aadb screenshot -s SID --file output.png  # save to file
```

#### logcat
```bash
aadb logcat -s SID --tail 100
aadb logcat -s SID --tag "ActivityManager" --level W
aadb logcat -s SID --filter "com.example" --seq 1 --limit 50  # paginated
aadb logcat -s SID --clear
```

#### shell
```bash
aadb shell -s SID -- "dumpsys battery"
aadb shell -s SID -- "pm list packages -3"
aadb shell -s SID --timeout 30 -- "am broadcast -a ACTION"
```

#### file operations
```bash
aadb file push -s SID local.txt /sdcard/
aadb file pull -s SID /sdcard/photo.jpg ./
aadb file list -s SID --path /sdcard/
aadb file stat -s SID --path /sdcard/file.txt
aadb file rm -s SID --path /sdcard/tmp
```

#### device
```bash
aadb device list                          # список подключенных устройств
aadb device info -s SID                   # модель, Android, батарея, память
aadb device info -s SID --battery         # только батарея
aadb device info -s SID --network         # только сеть
```

#### forward
```bash
aadb forward add -s SID tcp:8080 tcp:8080
aadb forward list -s SID
aadb forward remove -s SID tcp:8080
```

#### profiles
```bash
aadb profile create gaming                  # профиль с настройками
aadb profile create testing --init-script   # профиль с init скриптом
aadb profile list
aadb profile show gaming
aadb profile delete gaming
aadb connect --profile gaming               # подключиться с профилем
```

#### doctor & diagnostics
```bash
aadb doctor                                 # проверка adb, устройства
aadb version                                # метаданные версии
```

### Отличия от существующих ADB инструментов

| Характеристика | adb-claw | adbx-cli | agent-droid-bridge | android-emu-agent | adb-tui | **aadb** |
|---|---|---|---|---|---|---|
| **Go single binary** | ✅ | ❌ (TS) | ❌ (Python) | ❌ (Python) | ✅ | **✅** |
| **Session workflow** | ❌ | ❌ | ❌ (MCP) | ❌ (даемон) | ❌ (TUI) | **✅** |
| **Token economy** | ❌ | ❌ | ❌ | ❌ | ❌ | **✅** |
| **JSON contract** | ✅ | ❌ (текст) | ✅ (MCP) | ✅ | ✅ (MCP) | **✅** |
| **next_commands** | ❌ | ❌ | ❌ | ❌ | ❌ | **✅** |
| **Device bootstrap** | ❌ | ❌ | ❌ | ❌ | ❌ | **✅** |
| **Snapshot refs** | ❌ | ❌ | ❌ | ✅ (^a1) | ❌ | **✅ (@e1)** |
| **Profiles** | ✅ (apps) | ❌ | ❌ | ❌ | ❌ | **✅** |
| **Minimal deps** | ✅ | ❌ | ❌ | ❌ | ✅ | **✅** |
| **agent-* family** | ❌ | ❌ | ❌ | ❌ | ❌ | **✅** |

### Agent Instructions (AGENT_INSTRUCTIONS.md)

```markdown
# aadb Agent Instructions

`aadb` — Android Debug Bridge CLI для LLM-агентов.

## Install
```bash
npm i -g agent-aadb
aadb version
```

## First Connection

**1. USB (проводное подключение):**
```bash
aadb connect --auto -n myphone
# или явно:
aadb connect -s emulator-5554 -n myphone
```

**2. Беспроводное (Wi-Fi):**
```bash
aadb connect-wireless --pair 192.168.1.100:5555 -n myphone
```

## Normal Workflow
```bash
aadb observe -s SID --width 540        # снимок экрана + UI tree
aadb tap -s SID --ref @e1              # тап по ref
aadb type -s SID --text "hello"         # ввод текста
aadb key -s SID ENTER                  # клавиша
aadb session exec -s SID -- "dumpsys battery"
aadb session read -s SID --seq 1 --limit 50
aadb session close -s SID
```

## Token Economy
- `session exec` возвращает только метаданные (stdout_lines)
- `session read --seq N --limit M` — пагинированное чтение
- `--raw` только для пайпов
- `observe --width 540` уменьшает размер скриншота

## Security
- Пароли/токены только через env-переменные
- Нет флага `--password`
- Команды хешируются в audit логах
```

### Пример workflow для агента

```bash
# 1. Подключение (bootstrap)
aadb connect --auto -n test_device
# → {"ok":true, "sid":"a1b2", "next_commands":{...}}

# 2. Понять что на экране
aadb observe -s a1b2 --width 540
# → {"ok":true, "elements":[
#      {"ref":"@e1","text":"Get Started","type":"button"},
#      {"ref":"@i1","hint":"Email","type":"edittext"}
#    ]}

# 3. Взаимодействие
aadb tap -s a1b2 --ref @i1             # тап по полю email
aadb type -s a1b2 --text "user@test.com"
aadb tap -s a1b2 --ref @e1             # тап Get Started

# 4. Чтение результата
aadb observe -s a1b2 --width 540       # новый снимок

# 5. Закрытие
aadb session close -s a1b2
```

### План реализации (фазы)

**Phase 1 — Core (MVP)**
- [ ] Go project scaffold + Cobra
- [ ] `aadb connect` — USB bootstrap
- [ ] `aadb session exec/read/close` — session workflow
- [ ] `aadb observe` — screenshot + UI tree
- [ ] `aadb tap/type/key` — базовое взаимодействие
- [ ] JSON response envelope
- [ ] AGENT_INSTRUCTIONS.md

**Phase 2 — Extend**
- [ ] `aadb swipe/scroll`
- [ ] `aadb open` (deep link)
- [ ] `aadb app list/launch/stop/install`
- [ ] `aadb screenshot`
- [ ] `aadb device info`
- [ ] `aadb doctor`
- [ ] `aadb connect-wireless`

**Phase 3 — Advanced**
- [ ] `aadb logcat` (paginated)
- [ ] `aadb file push/pull`
- [ ] `aadb forward`
- [ ] `aadb profiles`
- [ ] `aadb connect --profile`
- [ ] agent help system (`--help` → JSON)
- [ ] npm distribution

**Phase 4 — Polish**
- [ ] Safety (защита от опасных shell команд)
- [ ] Audit logging
- [ ] Device profiles with init scripts
- [ ] Batch commands (как aget batch)
- [ ] Performance benchmarks
- [ ] Integration tests

---

### Заключение

Три проекта agent-assh, agent-aget, agent-asearch формируют зрелое семейство инструментов с единой дизайн-философией: Go single binary + Cobra + session workflow + JSON-first + token economy.

`aadb` — естественное продолжение этой линейки для Android-устройств. Он заполняет gap между существующими ADB-инструментами (которые либо не agent-first, либо имеют тяжелые зависимости) и философией agent-* семейства.

Ключевые unique selling points aadb:
1. Единый session-based workflow с assh/aget/asearch
2. Bootstrap в одну команду (как assh connect)
3. Snapshot refs для точного таргетинга (как aget)
4. Token-экономичный пагинированный вывод
5. Zero-config: только adb на PATH
6. Go single binary без зависимостей
