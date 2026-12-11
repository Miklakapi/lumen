# Configuration

Lumen reads one YAML file, `/etc/lumen.yaml`. Another file can be used with `--config`.

**A missing section or option turns the feature off.** Unknown fields are errors.

Commands never change this file. After editing it run `lumen apply`.

```yaml
editor: nano

kiosk:
  url: http://homeassistant.local:8123
  # restart: "00:00"

display:
  brightness: 50
  rotation: 270
  # resolution: 1920x1080
  hide_keyboard: true

idle:
  timeout: 90s
  brightness: 0

reboot:
  time: "00:00"
```

## editor

Program opened by `lumen edit`, default `nano`. It has to be installed.

## kiosk

| Option | Description |
|---|---|
| `url` | Page shown by Firefox, `http` or `https`. Required. |
| `restart` | `HH:MM`. Firefox restarts every day at this time, except in maintenance mode. Cannot be used together with `reboot`. |

## display

| Option | Description |
|---|---|
| `brightness` | `0`-`100`. Set at login and by `apply`. |
| `rotation` | `normal`, `90`, `180` or `270`. Leave unset when the desktop already rotates the screen. |
| `resolution` | e.g. `1920x1080` or `1920x1080@60`. The screen must support it, `wlr-randr` lists the modes. Leave unset to keep the system setting. |
| `hide_keyboard` | `true` turns the on-screen keyboard of Raspberry Pi OS off. After setting it back to `false` it returns at the next login. |

## idle

| Option | Description |
|---|---|
| `timeout` | Time without touch before dimming, e.g. `90s` or `5m`. Required. |
| `brightness` | Brightness while dimmed, default `0`. |

A touch brings back the previous brightness.

## reboot

| Option | Description |
|---|---|
| `time` | `HH:MM`. The system reboots every day at this time, except in maintenance mode. |

Remove the section when something else, e.g. a supervisor, takes care of the panel.
