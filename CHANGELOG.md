# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- Architecture description (`docs/architecture.md`) and the ADR set
  (ADR 0001–0012).
- Task backlog for the MVP and a YAML configuration example.
- Go module skeleton, Windows build script and CI workflow.
- Tray icons with stable GUID identity, context menu and Explorer restart
  recovery.
- YAML configuration with `cron` and ESPHome-like `time` rules, per-tracker
  time zones, color names and RGB triples, and hot reload.
- Embedded Material Design Icons set, so the application runs fully offline.
- Visibility rules (`visible`) with a 20-second reveal action for hidden
  trackers.
- Single instance, rotating structured log and autostart management from the
  menu and the command line.
- Bilingual README (`README.md`, `README.ru.md`).
- Release packaging: go-winres resources (icon, manifest, version info),
  GoReleaser configuration, release workflow and a manual test checklist.
- About dialog with version, repository URL, license, config and log paths,
  plus "Open repository" and "Copy repository URL" menu actions.
- Context menu regrouped into `Config` and `Help` submenus; autostart is a
  single checkable `Start at logon` item.

### Fixed

- Task Manager now shows the application name instead of the long description.
- The hidden window registers the application icon.
- Explicit AppUserModelID and window icons, so the shell and Task Manager use
  the application identity consistently.
- Release notes no longer include merge commits.
- GitHub Actions updated to Node 24-based versions.
