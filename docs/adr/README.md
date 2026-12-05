# Архитектурные решения (ADR)

Формат — MADR/Nygard ADR, по одному файлу на решение.

- `Proposed` — решение обсуждается, файл лежит в `docs/adr/`;
- `Accepted` — принято и действует, файл лежит в `docs/adr/accepted/`;
- `Superseded` — пересмотрено другим ADR (ссылка обязательна).

Нумерация сквозная, 4 цифры, с `0001`; `0000` — шаблон. Решение в рамках
задачи оформляется ADR, а задача ссылается на него номером (`ADR NNNN`).

## Реестр

| Номер | Решение | Статус |
|---|---|---|
| [0001](accepted/0001-stable-tray-icon-identity.md) | Стабильная идентичность иконок через GUID | Accepted |
| [0002](accepted/0002-per-rule-timezone-via-cron-tz.md) | Расписание: `cron` и ESPHome-подобный `time` | Accepted |
| [0003](accepted/0003-icon-rendering-and-fill.md) | Цвет через `fill` на корне `<svg>`, рендер 64×64 → PNG → HICON | Accepted |
| [0004](accepted/0004-offline-icon-fallback.md) | ~~Вшитые fallback-иконки при недоступности сети~~ | Superseded (ADR 0011) |
| [0005](accepted/0005-config-hot-reload-and-validation.md) | Хэш-опрос конфига, последний рабочий конфиг при ошибке | Accepted |
| [0006](accepted/0006-single-instance-and-second-launch.md) | Единственный экземпляр через именованный mutex | Accepted |
| [0007](accepted/0007-autostart-via-hkcu-run.md) | Автозапуск через `HKCU\...\Run`, флаги CLI и меню | Accepted |
| [0008](accepted/0008-file-logging-with-rotation.md) | Логирование `log/slog`, ротация lumberjack | Accepted |
| [0009](accepted/0009-explorer-restart-recovery.md) | Восстановление иконок по `TaskbarCreated` | Accepted |
| [0010](accepted/0010-config-format-yaml.md) | Формат конфига — YAML, строгий разбор | Accepted |
| [0011](accepted/0011-bundled-mdi-icons.md) | Вшитый набор MDI (`zip`), без сети | Accepted |
| [0012](accepted/0012-icon-visibility.md) | Видимость иконок и временный показ скрытых | Accepted |

## Шаблон

Шаблон нового решения — [0000-template.md](0000-template.md).
