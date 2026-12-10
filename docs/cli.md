# Command-line interface

```
lumen [flags] <command>
```

Run commands as the panel user, without `sudo`. Only `edit` needs `sudo`.

## Panel

| Command | Description |
|---|---|
| `apply` | Apply the configuration and check that Firefox is on the screen |
| `status` | Show what is running |
| `start` | Start the kiosk |
| `stop` | Stop the kiosk until the next start or login |
| `restart` | Restart the browser |
| `maintenance on` | Stop the kiosk and dimming, also after a reboot |
| `maintenance off` | Start them again |

## Screen

| Command | Description |
|---|---|
| `screen off` | Turn the backlight off. With dimming enabled a later touch turns it on. |
| `screen on` | Bring back the previous brightness |
| `brightness` | Show brightness |
| `brightness <0-100>` | Set brightness until the next `apply` or login |

## System

| Command | Description |
|---|---|
| `doctor` | Check what the panel needs. Changes nothing. |
| `logs` | Show the last 100 log lines, `-f` keeps following |
| `edit` | Open the configuration in the chosen `editor` and check it |
| `validate` | Check the configuration file |
| `migrate` | Move the old manual setup aside |
| `remove` | Delete the files that `apply` created |

`session-start`, `dim` and `restore` are used by the generated files.

## Flags

| Flag | Description |
|---|---|
| `-c`, `--config` | Path to the YAML file |
| `--json` | Status as JSON |
| `-f`, `--follow` | Follow logs |
| `-v`, `--version` | Show version |

## Exit codes

| Code | Meaning |
|---|---|
| `0` | Success |
| `1` | Error |
| `2` | Wrong usage |
| `3` | The kiosk is not working |
| `4` | No desktop session |

## Status as JSON

```json
{
  "healthy": true,
  "session": true,
  "maintenance": false,
  "url": "http://homeassistant.local:8123",
  "kiosk": "active",
  "on_screen": true,
  "idle": "active",
  "brightness": 50,
  "reboot": "00:00"
}
```
