# aadb Agent Instructions

`aadb` — Android Debug Bridge CLI для LLM-агентов. Позволяет управлять Android-устройствами через ADB с session-based workflow, JSON-контрактами и token-экономичным выводом.

## Install

```bash
npm i -g agent-aadb
aadb version
```

Или соберите из исходников:

```bash
git clone https://github.com/izzzzzi/agent-aadb
cd agent-aadb
go build -o aadb ./cmd/aadb
```

## Первое подключение

```bash
# Авто-определение устройства (USB)
aadb connect --auto -n myphone

# Явное указание серийника
aadb connect -s emulator-5554 -n testing

# Беспроводное подключение
aadb connect --wireless --addr 192.168.1.100:5555 -n remote
```

`connect` возвращает `sid` и `next_commands`:

```json
{"ok":true,"sid":"a1b2c3d4","session":"myphone",
 "device":{"serial":"RF8NA1...","model":"Pixel_8","api_level":35},
 "next_commands":{
   "exec":"aadb session exec -s a1b2c3d4 -- \"<command>\"",
   "read":"aadb session read -s a1b2c3d4 --seq 1 --limit 50",
   "observe":"aadb observe -s a1b2c3d4 --width 540",
   "close":"aadb session close -s a1b2c3d4"
 }}
```

## Основной workflow

```bash
# 1. Понять что на экране
aadb observe -s SID --width 540
# Возвращает refs @e1, @i1 для взаимодействия

# 2. Взаимодействие
aadb tap -s SID --ref @e1          # тап по ref
aadb tap -s SID --text "Submit"     # тап по тексту
aadb tap -s SID 540 960            # тап по координатам
aadb type -s SID --text "hello"    # ввод текста
aadb key -s SID ENTER              # клавиша

# 3. Чтение вывода
aadb session exec -s SID -- "dumpsys battery"
aadb session read -s SID --seq 1 --limit 50

# 4. Закрытие сессии
aadb session close -s SID
```

## Token Economy

- `session exec` возвращает только метаданные (`stdout_lines`, `stderr_lines`)
- `session read --seq N --limit M` — пагинированное чтение
- `observe --width 540` уменьшает размер скриншота
- `--raw` только для пайпов
- `--raw` на screenshot сохраняет в файл

## Команды

| Команда | Описание |
|---------|----------|
| `aadb connect --auto -n NAME` | Bootstrap сессии |
| `aadb observe -s SID --width 540` | Скриншот + UI tree |
| `aadb tap -s SID --ref @e1` | Тап по ref |
| `aadb tap -s SID --text "Button"` | Тап по тексту |
| `aadb tap -s SID 540 960` | Тап по координатам |
| `aadb type -s SID --text "..."` | Ввод текста |
| `aadb key -s SID HOME/BACK/ENTER` | Клавиши |
| `aadb scroll -s SID down --pages 3` | Скролл |
| `aadb open -s SID "https://..."` | Deep link |
| `aadb app list -s SID` | Список приложений |
| `aadb app launch -s SID com.example` | Запуск приложения |
| `aadb screen on/off/status` | Управление экраном |
| `aadb screenshot -s SID --file output.png` | Скриншот в файл |
| `aadb session exec -s SID -- "shell cmd"` | Shell команда |
| `aadb session read -s SID --seq 1 --limit 50` | Чтение вывода |
| `aadb doctor` | Проверка окружения |
| `aadb device list` | Список устройств |
| `aadb device info -s SID` | Информация об устройстве |

## Примеры workflow

### Навигация по приложению

```bash
aadb connect --auto -n test
# → {"ok":true, "sid":"a1b2", "next_commands":{...}}

aadb observe -s a1b2 --width 540
# → {"elements":[{"ref":"@e1","text":"Get Started","type":"button"}], "inputs":[]}

aadb tap -s a1b2 --ref @e1
aadb observe -s a1b2 --width 540

aadb session close -s a1b2
```

### Заполнение формы

```bash
aadb observe -s a1b2 --width 540
# → {"inputs":[{"ref":"@i1","hint":"Email","type":"edittext"}]}

aadb tap -s a1b2 --ref @i1
aadb type -s a1b2 --text "user@example.com"
aadb key -s a1b2 TAB
aadb key -s a1b2 ENTER
```

### Диагностика устройства

```bash
aadb doctor
# → {"checks":[{"name":"adb_installed","passed":true}, ...]}

aadb device info -s a1b2
# → {"info":{"model":"Pixel 8","android_version":"14","api_level":34,...}}

aadb screenshot -s a1b2 --file screen.png
```

## Безопасность

- API-ключи и пароли только через env-переменные
- Нет флага `--password`
- Команды хешируются в audit логах
- Сессии изолированы по SID

## Справка для агентов

```bash
aadb --help          # JSON-карта команд
aadb prompt           # Полная инструкция
aadb session --help   # JSON-карта команд сессии
```
