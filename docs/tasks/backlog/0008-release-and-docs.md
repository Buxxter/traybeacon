# 0008. Релизная упаковка и публикация

- Статус: Backlog
- Зависимости: 0006
- Ссылки: `docs/architecture.md` §13, `assets/app-icon/README.md`

## Цель

Готовый релиз на GitHub: `.exe` с иконкой и версией в свойствах, архив,
checksums, инструкция установки и пройденный чек-лист на чистой машине.

## Объём работ

1. `cmd/traybeacon/winres.json`: `RT_GROUP_ICON` из `assets/app-icon/`
   (`16/32/48/256`), `RT_VERSION` (версия, описание, `LegalCopyright`),
   `RT_MANIFEST` с `dpiAware`.
2. Генерация ресурсов: `go run github.com/tc-hib/go-winres@<pinned>` →
   `rsrc_windows_amd64.syso`; файл не коммитится (`*.syso` в `.gitignore`).
3. `scripts/build.ps1`: параметр `-Arch amd64|386`, вызов генерации
   ресурсов перед `go build`, версия из `git describe`.
4. `.goreleaser.yaml`: сборка `windows/amd64` (при необходимости `386`),
   zip-архивы, checksums, changelog, публикация GitHub Release по тегу;
   перед сборкой — генерация `.syso`.
5. `.github/workflows/release.yml` на пуш тега `v*`.
6. `docs/manual-test-checklist.md`: Win10/Win11, DPI 100/150/200,
   перезапуск Explorer, офлайн-старт, битый конфиг, скрытие/показ,
   автозапуск, 10 иконок, длинный тултип.
7. README (обе версии): раздел «установка из релиза».

## Что не входит

- MSI-установщик, подпись кода, автообновление.
- Публикация в Microsoft Store.
- Локальные файлы иконок — задача 0010.

## Критерии приёмки

- [ ] По тегу собирается GitHub Release с zip и checksums.
- [ ] В свойствах `.exe` видны версия и иконка приложения.
- [ ] Бинарник запускается на чистой Windows 10/11 без Go и без сети,
      окно консоли не появляется.
- [ ] Чек-лист пройден, результат отмечен в задаче.

## Ручная проверка (Windows 10/11)

1. Собрать релиз на чистом клоне, скачать артефакт из Release.
2. Пройти `docs/manual-test-checklist.md` целиком.
