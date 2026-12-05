# Архитектура утилиты `traybeacon`

Документ описывает устройство программы: компоненты, модель исполнения,
конвейер иконок и обработку ошибок. Ключевые решения вынесены в ADR —
см. `docs/adr/`.

## 1. Назначение и границы

Программа `traybeacon.exe` — фоновое приложение для Windows 10/11,
которое держит в системном трее одну или несколько иконок. Каждая иконка
отражает состояние своего *трекера*: набора правил расписания с
необязательной таймзоной. Раз в 15 секунд программа перечитывает
`config.yaml` рядом с `.exe` и обновляет иконку/цвет/подпись, если
итоговое состояние изменилось.

Вне границ: окно настроек, служба Windows, синхронизация между машинами,
уведомления (toast/balloon) как канал доставки сообщений, регистрация
типов файлов и протоколов, сетевые запросы (их нет вообще — ADR 0011).

## 2. Требования, влияющие на архитектуру

1. Один процесс — произвольное число иконок (HWND + стабильный GUID).
2. Прямые вызовы Win32 (`golang.org/x/sys/windows`), без GUI-фреймворков.
3. Правила расписания: 5-польный `cron` либо ESPHome-подобный блок `time`
   (`hours`, `minutes`, `days_of_week`, `days_of_month`, `months`);
   таймзона задаётся на трекере и может переопределяться в правиле
   (ADR 0002); `time/tzdata` вшита в бинарник.
4. Иконки — Material Design Icons, весь набор вшит в бинарник
   (`assets/mdi.zip`, ADR 0011); цвет через `fill`, рендер в 64×64 RGBA,
   PNG в `CreateIconFromResourceEx`.
5. Сеть не используется: ни загрузки, ни проверки обновлений.
6. Горячая перезагрузка конфига без перезапуска.
7. Контекстное меню по правому клику, выход с очисткой всех иконок.
8. Сборка: один `.exe`, `-H=windowsgui -s -w`.

Дополнения к исходному ТЗ (согласованы): офлайн-набор иконок,
восстановление после перезапуска Explorer, стабильные GUID, единственный
экземпляр, файловый лог, автозапуск, YAML-конфиг (ADR 0010),
`time`-синтаксис (ADR 0002).

## 3. Общая схема

```
 config.yaml
     │  (mtime/size → hash)
     ▼
 ConfigWatcher ──► Validator ──► Snapshot (atomic.Value)
                                      │
                                      ▼
              Ticker 15s ──► Evaluator (cron | time) ──► DesiredState
                                                      {icon, color, label, degraded}
                                      │
                                      ▼  PostMessage(WM_APP_STATE)
                          ┌───────────────────────────┐
                          │ UI thread (message loop)  │
                          │  TrayController           │
                          │   ├─ icons.Renderer ──► HICON (cache)
                          │   ├─ Shell_NotifyIconW (ADD/MODIFY/DELETE)
                          │   └─ TrackPopupMenu (WM_CONTEXTMENU)
                          └───────────────────────────┘
```

Поток данных односторонний: конфиг → снимок состояния → вычисление →
отрисовка. UI-поток — единственный, кто вызывает `Shell_NotifyIconW`.

## 4. Структура каталогов и пакеты

```
cmd/traybeacon/main.go   main: флаги, инициализация, запуск app.Run
cmd/traybeacon/winres.json  ресурсы .exe: иконка, манифест, version info
internal/app/             жизненный цикл, тикер, оркестрация, выход
internal/config/          загрузка, валидация, наблюдение за файлом
internal/schedule/        разбор cron/time, вычисление активного правила
internal/icons/           zip-набор MDI, fill, рендер, HICON
internal/tray/            скрытое окно, оконная процедура, меню, notify
internal/win32/           обёртки над syscall: user32, shell32, gdi32
internal/logging/         файловый лог с ротацией
assets/mdi.zip            вшитый набор иконок: <name>.svg + LICENSE + NOTICE
assets/mdi/VERSION        версия набора MDI
assets/app-icon/          исходники иконки приложения (psd и png 16–256)
assets/config.template.yaml  шаблон config.yaml для первого запуска (ADR 0011)
scripts/update-mdi.ps1    пересборка zip из фиксированного тега MDI
scripts/build.ps1         сборка bin/traybeacon.exe + генерация ресурсов
docs/                     архитектура, ADR, задачи, чек-лист релиза
config.example.yaml       пример конфигурации (значения на английском)
README.md, README.ru.md   документация для пользователя (EN / RU)
LICENSE, NOTICE, CHANGELOG.md
.goreleaser.yaml          релизные артефакты, zip, checksums
.github/workflows/ci.yml  go vet, go test, build на windows-latest
.github/workflows/release.yml  релиз по тегу v*
```

Пакет `win32` не знает о конфиге и трекерах, `tray` не знает о расписании,
`schedule` не знает о Win32 — зависимости направлены к `app`.

## 5. Модель исполнения и потоки

| Поток | Ответственность |
|---|---|
| main goroutine | создание скрытого окна, `GetMessageW`-цикл, выход |
| watcher goroutine | раз в 15 с: хэш файла, парсинг, публикация снимка |
| render workers | рендер SVG в HICON, без сети и без блокировок UI |
| UI thread | `Shell_NotifyIconW`, меню, `DestroyIcon`, восстановление |

Правила:

1. Все операции с треем и `DestroyIcon` — только на UI-потоке
   (сообщение `WM_APP_STATE`, `WM_APP_RECONFIG`).
2. Снимок конфига и вычисленное состояние передаются через
   `atomic.Value`, без общих изменяемых структур.
3. Рендер иконки выполняется в воркере, результат (`HICON`) передаётся
   на UI-поток.
4. Один оконный класс, одно скрытое окно на процесс; иконки различаются
   парой `(hwnd, guid)` (см. ADR 0001).

## 6. Жизненный цикл

**Запуск:** проверка единственного экземпляра (mutex) → регистрация класса
окна → создание скрытого окна → `RegisterWindowMessageW("TaskbarCreated")`
→ загрузка и валидация конфига; если `config.yaml` отсутствует, он один раз
создаётся из `assets/config.template.yaml` (ADR 0011) (ошибка не фатальна:
включается деградация) → первая оценка состояния → `NIM_ADD` для всех
трекеров (или для служебной иконки, если трекеров нет) → старт тикера →
цикл сообщений.

**Тик (15 с):** проверка файла → при изменении парсинг → оценка правил →
сравнение `(icon, color, label, degraded)` с текущим → при отличии
`NIM_MODIFY` (и `DestroyIcon` старой иконки после успешной замены).

**Выход:** по меню — `NIM_DELETE` всех иконок → `DestroyIcon` → `PostQuitMessage`
→ `DestroyWindow`. Аварийный выход по `WM_ENDSESSION` — та же очистка.

**Пустой конфиг:** показывается служебная иконка `mdi:calendar-blank`
с подписью «Нет трекеров» — иначе меню «Выход» недоступно.

## 7. Конфигурация

Файл — `config.yaml` рядом с `.exe` (подробности — ADR 0010).
Схема — маппинг `id → трекер` (аналог `services` в docker-compose),
порядок ключей задаёт порядок иконок (см. `config.example.yaml`):

```yaml
deepseek-api:                  # stable icon identity
  name: DeepSeek API           # human-readable name
  icon: mdi:robot
  color: "#3498db"
  label: Off-peak discount
  tz: UTC                      # optional, system zone by default
  visible: true                # optional, false hides the icon
  rules:                       # first match wins
    - time:                    # ESPHome-like window, AND across fields
        hours: 1-3,6-9
        days_of_week: MON-FRI
      icon: mdi:fire
      color: "#f39c12"
      label: Peak hours (weekdays, UTC)
    - cron: "0 2 * * *"        # cron is an alternative to `time`
      icon: mdi:cloud-upload
      label: Backup running
```

`cron` и `color` записываются в кавычках: `*` в начале значения — это
YAML-алиас, а `#` открывает комментарий.

Правила проверки:

1. `id` (ключ маппинга): 1–64 символа, `[A-Za-z0-9._-]`, уникален;
   из него строится GUID иконки, а порядок ключей в файле задаёт порядок
   иконок в трее.
2. `name`: необязательное человекочитаемое имя, до 120 символов; на
   идентичность иконки не влияет.
3. `icon`: обязательный префикс `mdi:`, имя `^[a-z0-9]+(-[a-z0-9]+)*$`,
   до 64 символов. Локальные файлы не поддерживаются (бэклог).
4. `color`: `^#[0-9a-fA-F]{6}$`, `rgb(r,g,b)` (также `(r,g,b)` и `r,g,b`,
   компоненты 0–255) либо имя из фиксированного набора
   (`red`, `green`, `blue`, `yellow`, `orange`, `purple`, `gray`,
   `black`, `white`, `teal`, `pink`, `brown`); приводится к `#RRGGBB`.
   По умолчанию `#FFFFFF`.
5. `label`: строка, до 120 символов, по умолчанию — `name`, затем `id`.
6. Правило содержит ровно одно из полей `cron` или `time`.
   `cron` — 5 полей; `time` — допустимые значения полей (`hours` 0–23,
   `minutes` 0–59, `days_of_month` 1–31, `months` 1–12, `days_of_week`
   0–7/`MON`–`SUN`).
7. `tz`: на трекере (по умолчанию системная зона, явное `System`
   допустимо) и опционально в правиле; `time.LoadLocation` должен успеть.
8. Поля состояния правила наследуют значения трекера по отдельности
   (частичное переопределение). Переопределяемы: `icon`, `color`, `label`,
   `tz`, `visible`; `id`, `name` и `rules` правилом изменить нельзя.
9. `visible`: bool, по умолчанию `true`; `false` скрывает иконку
   (`NIM_DELETE`). Наследуется правилом; на вычисление состояния не влияет
   (ADR 0012).
10. Неизвестные поля — ошибка разбора (`KnownFields(true)`), чтобы опечатка
    в ключе не игнорировалась молча.
11. Файл — UTF-8 без BOM, ровно один YAML-документ, размер до 1 МиБ.

Порядок правил — приоритет: побеждает первое совпавшее. Если ни одно не
совпало — базовое состояние трекера.

Валидация целиком — «всё или ничего»: при ошибке хотя бы одного трекера
остаётся предыдущий рабочий конфиг, а состояние помечается `degraded`
(см. раздел 11 и ADR 0005). Исключение — неизвестное имя `mdi:`-иконки:
это не ошибка конфига, а мягкая деградация конкретной иконки (ADR 0011).

## 8. Вычисление состояния

```
now    := time.Now()
minute := now.Truncate(time.Minute)
probe  := minute.Add(-time.Nanosecond)

for rule in tracker.rules:
    loc := rule.TZ ?? tracker.TZ ?? time.Local
    match := false
    if rule.Cron != nil:
        sched := rule.Schedule        // CRON_TZ=<tz> <cron>
        match = sched.Next(probe.In(loc)).Equal(minute.In(loc))
    else:
        match = rule.Time.Match(minute.In(loc))   // AND по полям

    if match:
        return merge(tracker.base, rule)
return tracker.base
```

`time.Match` сравнивает минуты, часы, день месяца, месяц и день недели
с наборами допустимых значений, вычисленными при разборе правила.
Внутри одной минуты состояние постоянно, поэтому тикер в 15 секунд
не «мигает» на границе. DST наследуется от стандартной библиотеки:
пропущенный локальный час не срабатывает, повторяющийся — срабатывает
дважды.

## 9. Конвейер иконок

```
"mdi:flash" ─► имя "flash" ─► индекс assets/mdi.zip ─► SVG (кэш в памяти)
                                                         │
                                                         ▼
                              fill на корне <svg> ─► oksvg/rasterx
                                                         │
                                                         ▼
                              PNG 64×64 ─► CreateIconFromResourceEx ─► HICON
                                                         │
                                                         ▼
                              кэш HICON по (icon, color) со счётчиком ссылок
```

1. `assets/mdi.zip` вшит через `go:embed`; при старте строится индекс
   `name → *zip.File`, распакованные SVG кэшируются в памяти (ADR 0011).
2. Имя иконки валидируется: `mdi:` + `[a-z0-9-]`; запись zip проверяется
   на отсутствие `..`, `/`, `\`.
3. Цвет наносится на корневой `<svg>`; существующие `fill="none"`
   не перетираются (ADR 0003).
4. Кэш HICON: ключ `(icon, color)`, счётчик ссылок; `DestroyIcon` — только
   когда HICON больше не показан и заменён.
5. Неизвестное имя: рендерится `mdi:help-circle`, в подпись добавляется
   суффикс `[!]`, в лог — предупреждение.
6. Сетевого кода, дискового кэша иконок и повторов нет.

## 10. Взаимодействие с оболочкой

- Иконка: `Shell_NotifyIconW(NIM_ADD|NIM_MODIFY|NIM_DELETE)`.
  `hWnd` — скрытое окно, `guidItem` — UUIDv5(`id`), `uID` — индекс
  для маршрутизации кликов. `NIF_MESSAGE | NIF_ICON | NIF_TIP | NIF_SHOWTIP`.
- Клик: `WM_CONTEXTMENU` из callback-сообщения → меню.
- Меню: строки-статусы видимых трекеров (disabled), для скрытых —
  «Show "<label>" for 20 seconds» (ADR 0012); подменю `Config`
  («Reload config», «Open config.yaml»); пункт `Start at logon`
  с галочкой при включённом автозапуске; подменю `Help`
  («About Tray Beacon», «Open repository», «Copy repository URL»);
  «Exit». Перед `TrackPopupMenu` —
  `SetForegroundWindow(hwnd)`, после — `PostMessage(WM_NULL)`, иначе меню
  не закрывается по клику вне его.
- Перезапуск Explorer: по `TaskbarCreated` — повторный `NIM_ADD` всех
  иконок с теми же GUID (ADR 0009).

## 11. Ошибки и деградация

| Ситуация | Поведение |
|---|---|
| `config.yaml` отсутствует на старте | создаётся шаблон с комментариями (ADR 0011), далее служебная иконка «Нет трекеров» |
| YAML не парсится при старте | то же, лог, повтор каждые 15 с |
| YAML не парсится при работе | остаётся последний рабочий конфиг, суффикс `[!]` |
| неизвестное имя `mdi:` | `help-circle`, суффикс `[!]`, лог |
| все трекеры скрыты (`visible: false`) | служебная иконка `all hidden` с меню |
| второй экземпляр | сигнал «перечитать конфиг» первому, выход |
| иконка не помещается в трее | ничего: оверфлоу Windows |

Ни одна ошибка конфигурации не приводит к аварийному завершению процесса.

## 12. Логирование

Файл `%LOCALAPPDATA%\traybeacon\app.log` (fallback — каталог `.exe`),
логирование через `log/slog`, ротация `lumberjack` при 1 МиБ с одним
бэкапом, уровень `info` по умолчанию, `debug` по флагу.
Пишутся: старт/выход, смена состояния трекера, неизвестные иконки,
ошибки конфига, перезапуск Explorer. Значения секретов не логируются.

## 13. Сборка и выпуск

```
.\scripts\build.ps1                  # ресурсы + сборка
.\scripts\build.ps1 -SkipResources   # офлайн, если .syso уже сгенерирован
```

`CGO_ENABLED=0`, `GOARCH=amd64` (параметр `-Arch`). Ресурсы `.exe` —
иконка 16/32/48/256, манифест `per-monitor v2`/`asInvoker` и version info —
генерируются `go-winres` из `cmd/traybeacon/winres.json` в
`cmd/traybeacon/rsrc_windows_<arch>.syso`; файл не коммитится. Прямой
`go build` без ресурсов тоже работает, но `.exe` остаётся без иконки
и версии.

Релиз собирается GoReleaser по `.goreleaser.yaml` в workflow
`.github/workflows/release.yml` при пуше тега `v*`: zip-архив
`windows_amd64`, checksums, GitHub Release. Чек-лист ручной проверки —
`docs/manual-test-checklist.md`. Обновление набора иконок —
`scripts/update-mdi.ps1` + пересборка.

## 14. Тестирование

| Уровень | Что проверяется |
|---|---|
| unit `schedule` | `time`-матчер (AND, границы, списки, шаги), cron, таймзоны, DST |
| unit `config` | валидация, наследование, дубликаты имён, YAML-крайние случаи |
| unit `icons` | индекс zip, защита путей, вставка `fill`, `help-circle` при промахе |
| integration | `NIM_ADD` в тестовом окне (только windows-latest в CI) |
| manual | Win10/Win11, DPI 100/150/200, перезапуск Explorer, офлайн |

## 15. Соглашения проекта

Проект учебный и публикуется на GitHub, поэтому:

1. Структура — по Standard Go Project Layout: `cmd/`, `internal/`,
   `docs/`, `.github/workflows/`; `vendor/` и cgo не используются.
2. Код, комментарии, примеры конфига, имена веток и сообщения коммитов —
   на английском языке.
3. README — две версии: `README.md` (английский, основной для GitHub)
   и `README.ru.md` (русский); в начале каждого — ссылка на другой язык.
4. Рабочая документация (`docs/architecture.md`, ADR, задачи) ведётся
   на русском; решение о переводе для публикации принимается отдельно.
5. Обязательные файлы репозитория: `LICENSE`, `NOTICE`, `CHANGELOG.md`,
   `.gitignore`, `config.example.yaml`, `assets/mdi.zip`, оба README.
6. Перед публикацией: проверка на реальные адреса и секреты (правило
   из `AGENTS.md`), `go vet`, `go test`, сборка в CI.

## 16. Открытые вопросы

1. Имя продукта: каталог репозитория всё ещё называется `tray-shcedule`;
   переименовать в `traybeacon` вручную — у агента нет прав на родительский
   каталог.
2. CI: GitHub Actions `windows-latest` или только локальный скрипт.
3. Лицензия приложения: MIT или Apache-2.0 (лицензия набора MDI —
   отдельно, Apache-2.0).
