# Tray Beacon

Tray Beacon is a lightweight Windows tray application that shows schedule
indicators as notification-area icons. One process, any number of icons,
configured in YAML and reloaded on the fly.

Русская версия: [README.ru.md](README.ru.md).

> Status: MVP, distributed as a GitHub release. Windows 10/11 x64 is the
> supported platform.

## Features

- any number of tray icons in one process; each icon has a stable GUID, so
  the place you pin it to survives restarts and Explorer restarts;
- schedules written as classic `cron` or as ESPHome-like `time` windows
  (`hours`, `minutes`, `days_of_week`, `days_of_month`, `months`);
- time zones per tracker, overridable per rule;
- icons from the bundled Material Design Icons set — the application never
  touches the network;
- hot reload of `config.yaml` every 15 seconds, plus a "Reload config" menu
  item;
- visibility control: a tracker can be hidden during a rule window and shown
  again later; hidden trackers can be revealed for 20 seconds;
- single instance: a second launch only asks the running one to reload;
- structured rotating log;
- autostart management from the menu or the command line.

## Requirements

- Windows 10 or 11, x64;
- Go 1.26 or newer to build from source (the module declares `go 1.26.0`;
  with an older toolchain Go either downloads a newer one or refuses to
  build).

## Quick start

1. Build the executable (see [Build](#build)) or copy `bin\traybeacon.exe`
   anywhere.
2. Run it once: a commented `config.yaml` appears next to the executable.
3. Edit the trackers and save the file — changes apply within 15 seconds.
4. Right-click any tray icon for the menu.

### Install from a release

Download `traybeacon_<version>_windows_amd64.zip` from
[GitHub Releases](https://github.com/buxxter/traybeacon/releases), extract it
anywhere and run `traybeacon.exe`.

Minimal configuration:

```yaml
example:
  name: Example tracker
  icon: mdi:calendar-clock
  color: "#3498db"
  rules:
    - time:
        hours: 9-18
        days_of_week: MON-FRI
      icon: mdi:briefcase
      color: "#2ecc71"
      label: Work hours
```

A longer example lives in [config.example.yaml](config.example.yaml).

## Configuration

`config.yaml` is a mapping of tracker ids to trackers, similar to `services`
in docker-compose:

```yaml
deepseek-api:              # id: stable icon identity
  name: DeepSeek API       # human-readable name
  icon: mdi:robot          # required
  color: "#3498db"
  tz: UTC
  visible: true
  rules: ...
```

The id is the identity of the icon: changing `name` keeps the icon where the
user put it, changing the id creates a new icon.

### Tracker fields

| Field     | Required | Overridable in rules | Default           | Description                                                       |
|-----------|----------|----------------------|-------------------|-------------------------------------------------------------------|
| `name`    | no       | no                   | —                 | Human-readable name; used as the tooltip when `label` is empty    |
| `icon`    | yes      | yes                  | — (required)      | `mdi:<name>` from the bundled Material Design Icons set; unknown names fall back to `help-circle` |
| `color`   | no       | yes                  | `#FFFFFF`         | Icon color                                                        |
| `label`   | no       | yes                  | `name`, then id   | Tooltip text, up to 120 characters                                |
| `tz`      | no       | yes                  | `System`          | IANA time zone; `System` is also accepted                         |
| `visible` | no       | yes                  | `true`            | `false` hides the icon                                            |
| `rules`   | no       | no                   | `[]`              | Ordered list of rules; the first match wins                       |

### Rules

Every rule contains exactly one of `cron` or `time`:

```yaml
rules:
  # classic five fields: minute hour day-of-month month day-of-week
  - cron: "0 2 * * *"
    icon: mdi:cloud-upload
    label: Backup running

  # ESPHome-like window; all fields are ANDed
  - time:
      hours: 9-18
      minutes: "*"
      days_of_week: MON-FRI
    icon: mdi:briefcase
```

Values use cron-like syntax: `*`, `5`, `1-3`, `1,5,9`, `1-3,6-9`, `/15`,
`0-30/5`. Bounds are inclusive by unit, so `hours: 1-3` covers 01:00:00
through 03:59:59. `days_of_week` accepts `MON`–`SUN` or `0`–`7` (both `0` and
`7` mean Sunday). Missing fields mean `*`; seconds are not supported because
the state is polled every 15 seconds.

A rule may override `icon`, `color`, `label`, `tz` and `visible`. It cannot
change `id`, `name` or the rules list; omitted fields are inherited from the
tracker.

### Colors

`color` accepts:

- `#RRGGBB` (for example `#e74c3c`);
- `rgb(255, 0, 0)`, `(255, 0, 0)` or `255, 0, 0`;
- a name from a fixed set: `red`, `green`, `blue`, `yellow`, `orange`,
  `purple`, `gray`, `black`, `white`, `teal`, `pink`, `brown`.

All forms are normalized to `#RRGGBB`.

### Time zones and DST

`tz` is applied to the rule schedule. During a daylight-saving transition,
a local hour that does not exist is skipped and a repeated hour matches
twice — the behaviour of the Go standard library.

### Visibility and hidden icons

Windows decides on its own whether an icon sits in the visible corner of the
taskbar or in the "hidden icons" overflow, and applications cannot promote
icons. `visible: false` removes the icon entirely (`NIM_DELETE`).

To bring a hidden tracker back, open the menu: hidden trackers are listed as
`Show "<label>" for 20 seconds`. During that window the icon is registered
again, so it can be dragged into the visible area; Windows remembers this for
its GUID.

If every tracker is hidden, a service icon "all hidden" is shown, so the menu
and the reveal action stay available.

### Invalid configuration

The whole file is rejected if any tracker is invalid; the previous good
configuration keeps running and tooltips get a `[!]` suffix. Unknown
`mdi:` names are not fatal: the icon falls back to `help-circle` with the
same suffix.

## Menu

- tracker statuses (disabled entries);
- `Show "<label>" for 20 seconds` for hidden trackers;
- `Config` submenu: `Reload config`, `Open config.yaml`;
- `Start at logon` — checked when autostart is enabled;
- `Help` submenu: `About Tray Beacon`, `Open repository`,
  `Copy repository URL`;
- `Exit`.

## Logging

Log file: `%LOCALAPPDATA%\traybeacon\app.log` (falls back to the executable
directory). Logging uses `log/slog`, rotation uses lumberjack: 1 MiB per file,
one backup. Records include a `component` attribute (`main`, `app`, `tray`).
`-debug` enables debug records.

## Autostart

Either use the menu item, or the command line:

```powershell
.\traybeacon.exe -autostart install
.\traybeacon.exe -autostart remove
```

The command writes/removes the `traybeacon` value in
`HKCU\Software\Microsoft\Windows\CurrentVersion\Run`, quoted. If the
executable is moved later, re-run `install`.

## Build

```powershell
.\scripts\build.ps1
```

or directly:

```powershell
go build -trimpath -ldflags="-H=windowsgui -s -w" -o bin/traybeacon.exe ./cmd/traybeacon
```

The result is a single self-contained `.exe` with no console window. The
`-H=windowsgui` flag matters: without it the binary is a console application.

`build.ps1` additionally generates the executable resources (icon, manifest,
version info) with go-winres; the first run downloads the tool into the Go
module cache. Use `-SkipResources` for an offline build when
`cmd/traybeacon/rsrc_windows_amd64.syso` already exists. The `-Arch` parameter
selects the target architecture. The script refuses to build while an instance
is running from the output path — exit Tray Beacon first.

## Tests

```powershell
go test ./...
go vet ./...
```

## How it works

Every 15 seconds the application re-reads `config.yaml` (only when its hash
changed), evaluates the rules and updates the icons and tooltips. Icons are
identified by a UUIDv5 derived from the tracker id, so the shell keeps their
position. After an Explorer restart the icons are re-added automatically.

Design documents — architecture, ADRs and the task backlog — live in
[docs/](docs/) and are written in Russian.

## Known issues

- Windows 10 Task Manager may show an icon inherited from the shell cache or
  from a tray tracker instead of the application icon; Windows 11 shows the
  application icon. The tray icon and the executable icon are correct.
- There is no auto-update: check the releases page manually.
- The executable is not code-signed, so SmartScreen may warn on first launch.
- Local icon files and x86 builds are not supported yet.

## License

MIT — see [LICENSE](LICENSE). The bundled icon set is Material Design Icons,
distributed under Apache-2.0; attribution is kept in `NOTICE` inside the icon
bundle (`assets/mdi.zip`).
