# 0008. Релизная упаковка и публикация

- Статус: Done
- Зависимости: 0006
- Ссылки: `docs/architecture.md` §13, `docs/manual-test-checklist.md`, `assets/app-icon/README.md`

## Итог

Релизы опубликованы на GitHub:
[`v0.1.0`](https://github.com/Buxxter/traybeacon/releases/tag/v0.1.0) —
первый MVP, [`v0.1.1`](https://github.com/Buxxter/traybeacon/releases/tag/v0.1.1) —
исправления метаданных и идентичности приложения.

## Сделано

1. `cmd/traybeacon/winres.json`: `RT_GROUP_ICON` из четырёх PNG
   (`16/32/48/256`), `RT_VERSION` (`FileDescription: Tray Beacon`),
   `RT_MANIFEST` (`per-monitor v2`, `asInvoker`, Common Controls).
2. `go-winres` генерирует `cmd/traybeacon/rsrc_windows_<arch>.syso`;
   файл в `.gitignore`, ресурсы проверены извлечением.
3. `scripts/build.ps1`: `-Arch`, `-SkipResources`, проверка запущенного
   экземпляра, версия файла из git-тега.
4. `.goreleaser.yaml`: zip `windows_amd64`, checksums, changelog без
   merge-коммитов; GoReleaser `v2.5.1`.
5. `.github/workflows/release.yml`: job `test` на Windows, job `release`
   на Linux, версия из тега, публикация GitHub Release.
6. `.github/workflows/ci.yml`: ресурсы, сборка, upload-artifact.
7. `docs/manual-test-checklist.md`.
8. README (EN/RU): установка из релиза, ресурсы сборки, известные
   ограничения.
9. GitHub Actions обновлены до Node 24-версий
   (`checkout@v7`, `setup-go@v7`, `upload-artifact@v7`,
   `goreleaser-action@v7`).

## Проверено

- `v0.1.0`: артефакт скачан, внутри `traybeacon.exe` (8,08 МБ),
  `config.example.yaml`, `LICENSE`, оба README; `FileVersion`/`ProductVersion`
  `0.1.0`; PE subsystem 2 (GUI); checksum совпадает с `checksums.txt`.
- Прогон на чистой Windows 10 VM без Go: приложение работает.
- `FileDescription` и иконка окна/AUMID добавлены в `v0.1.1`
  (в Win11 Диспетчер задач показывает иконку приложения; в Win10 —
  известное ограничение, описано в README).

## Критерии приёмки

- [x] Ресурсы `.exe` (иконка, манифест, version info) генерируются.
- [x] По тегу собирается GitHub Release с zip и checksums.
- [x] В свойствах `.exe` видны версия и иконка приложения.
- [x] Бинарник запускается на чистой Windows 10 без Go и без сети,
      окно консоли не появляется.
- [x] Чек-лист пройден на чистой ВМ.

## Замечания на будущее

- Автообновление и подпись кода не реализованы.
- Локальные файлы иконок — задача 0010.
