# Manual test checklist

Release: `<version>`  
Date: `<date>`  
Machine: `<Windows edition, build, DPI, architecture>`

Run every item on a machine without Go installed. Mark `[x]` when passed.

## Install and start

- [ ] Download the release zip, extract to a folder without spaces first.
- [ ] Different folder with spaces and non-ASCII characters in the path.
- [ ] Start `traybeacon.exe`: no console window appears.
- [ ] `config.yaml` is created next to the executable and contains comments.
- [ ] Second start does not duplicate icons; the log records a reload signal.

## Icons

- [ ] At least two trackers show different icons and colors.
- [ ] Tooltip shows the current label (default, rule override, `[!]` suffix).
- [ ] Unknown `mdi:` name falls back to `help-circle`.
- [ ] Icon file properties show the Tray Beacon icon and version.

## Schedule

- [ ] A rule that matches now switches the icon within 15 seconds.
- [ ] `cron` and `time` rules both switch as expected.
- [ ] A tracker with `tz: UTC` differs from the local zone at the expected time.
- [ ] At a minute boundary the icon switches once, without flicker.

## Configuration

- [ ] Editing `config.yaml` applies within 15 seconds without a restart.
- [ ] `Reload config` applies changes immediately.
- [ ] A broken YAML keeps the last state and shows `[!]`; fixing it clears the mark.
- [ ] An empty file shows the "no trackers" service icon.
- [ ] A tracker id rename creates a new icon; a `name` rename keeps the position.

## Visibility

- [ ] `visible: false` removes the icon during the rule window.
- [ ] A hidden tracker can be shown for 20 seconds from the menu.
- [ ] If everything is hidden, the "all hidden" icon stays and the menu works.

## Menu

- [ ] Status lines are disabled and readable.
- [ ] `Config` submenu: `Reload config` and `Open config.yaml` work.
- [ ] `Start at logon` toggles the Run value and shows a check mark.
- [ ] `Help` submenu: About shows the version, repository URL, config and log
      paths; `Open repository` opens the project page; `Copy repository URL`
      puts the URL on the clipboard.
- [ ] `Exit` removes all icons and ends the process.

## Autostart

- [ ] `-autostart install`, sign out and in: the application starts.
- [ ] `-autostart remove`, sign out and in: the application does not start.

## System integration

- [ ] Task Manager → Restart Explorer: icons return automatically.
- [ ] DPI 100%, 150%, 200%: icon and menu remain usable.
- [ ] Log file is written to `%LOCALAPPDATA%\traybeacon\app.log`.
- [ ] Rotation: the log does not grow without bound.

## Offline and errors

- [ ] Start with network disabled: icons still render (embedded set).
- [ ] Missing `mdi:` icon, invalid cron, invalid color: clear error in the log,
      previous state preserved.

## Cleanup

- [ ] Exit removes icons and leaves no `traybeacon` process.
- [ ] Removing the folder together with `config.yaml` leaves no startup entry
      (run `-autostart remove` first).
