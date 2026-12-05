# Application icon

Source and export files for the `traybeacon.exe` icon. Keep the PSD and the
PNG exports in sync when the artwork changes.

| File              | Purpose                                  |
|-------------------|------------------------------------------|
| `app-icon.psd`    | editable source (Photoshop)              |
| `app-icon.png`    | master export, highest resolution        |
| `app-icon-256.png`| 256×256 export                           |
| `app-icon-48.png` | 48×48 export                             |
| `app-icon-32.png` | 32×32 export                             |
| `app-icon-16.png` | 16×16 export                             |

The Windows `.ico` resource and version metadata are produced from these files
in the release task (0008); the PSD remains the source of truth for artwork
changes.
