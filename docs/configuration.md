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

log:
  level: warn
  loki:
    url: https://loki.example/loki/api/v1/push
    timeout: 3s
    basic_auth:
      username: lumen
      password: secret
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

## log

Sends errors to Grafana Loki. The journal always gets everything, so `lumen logs` does not change.

| Option | Description |
|---|---|
| `level` | `debug`, `info`, `warn` or `error`. Records from this level up go to Loki, default `warn`. |
| `loki.url` | Push endpoint, `http` or `https`. Required. |
| `loki.timeout` | Time to wait for Loki, default `3s`. A record that cannot be sent is only in the journal. |
| `loki.basic_auth` | `username` and `password`. |
| `loki.insecure_skip_verify` | `true` accepts any TLS certificate. For testing only. |

Only commands that nobody runs in a terminal are sent: the ones started by the services and timers that `apply` creates. Each line has the labels `job=lumen` and `host`.

The password is in this file, which the panel user has to read. Let `lumen doctor` check that others cannot:

```bash
sudo chown root:$USER /etc/lumen.yaml
sudo chmod 640 /etc/lumen.yaml
```
