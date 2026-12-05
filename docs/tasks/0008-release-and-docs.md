# 0008. Релизная упаковка и публикация

- Статус: Active
- Зависимости: 0006
- Ссылки: `docs/architecture.md` §13, `docs/manual-test-checklist.md`, `assets/app-icon/README.md`

## Цель

Готовый релиз на GitHub: `.exe` с иконкой и версией в свойствах, архив,
checksums, инструкция установки и пройденный чек-лист на чистой машине.

## Сделано

1. `cmd/traybeacon/winres.json`: `RT_GROUP_ICON` из четырёх PNG
   (`16/32/48/256`), `RT_VERSION`, `RT_MANIFEST` (`per-monitor v2`,
   `asInvoker`, Common Controls).
2. `go-winres` генерирует `cmd/traybeacon/rsrc_windows_<arch>.syso`;
   файл в `.gitignore`, ресурсы проверены извлечением (`APP_0000.ico` —
   4 размера, манифест с DPI-awareness).
3. `scripts/build.ps1`: параметры `-Arch`, `-SkipResources`; номер версии
   файла вычисляется из git-тега, `main.version` — из `git describe`.
4. `.goreleaser.yaml`: zip `windows_amd64`, checksums, changelog,
   GitHub Release; `before` — `go mod tidy`.
5. `.github/workflows/release.yml` по тегу `v*`: `fetch-depth: 0`,
   проверка `go mod tidy` без диффа, `go vet`, `go test`, генерация
   ресурсов с версией из тега, затем GoReleaser `v2.5.1`.
6. `.github/workflows/ci.yml`: генерация ресурсов перед сборкой и загрузка
   артефакта `traybeacon-windows-amd64` (`actions/upload-artifact@v4`).
7. `docs/manual-test-checklist.md` — полный чек-лист.
8. README (EN/RU): раздел установки из релиза и про ресурсы сборки.
9. Конфиг GoReleaser проверен валидатором: схема исправлена (`format: zip`
   для v2.5.1); полная проверка требует настроенного git-remote.

## Осталось

1. Создать репозиторий на GitHub и запушить `main`.
2. Поставить тег `v0.1.0`, проверить workflow `release`, скачать артефакт.
3. Пройти `docs/manual-test-checklist.md` на чистой машине.
4. После успешного релиза перевести задачу в `done/`.

## Что не входит

- MSI-установщик, подпись кода, автообновление.
- Публикация в Microsoft Store.
- Локальные файлы иконок — задача 0010.

## Критерии приёмки

- [x] Ресурсы `.exe` (иконка, манифест, version info) генерируются локально.
- [ ] По тегу собирается GitHub Release с zip и checksums.
- [ ] В свойствах `.exe` видны версия и иконка приложения.
- [ ] Бинарник запускается на чистой Windows 10/11 без Go и без сети,
      окно консоли не появляется.
- [ ] Чек-лист пройден, результат отмечен в задаче.

## Ручная проверка (Windows 10/11)

1. Собрать релиз на чистом клоне, скачать артефакт из Release.
2. Пройти `docs/manual-test-checklist.md` целиком.
