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

guard:
  limit: 1500MiB

log:
  level: info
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

The first touch only brings back the previous brightness, it does not reach the page.

## reboot

| Option | Description |
|---|---|
| `time` | `HH:MM`. The system reboots every day at this time, except in maintenance mode. |

Remove the section to use `kiosk.restart` instead, or `guard` alone.

## guard

Restarts Firefox when it keeps too much memory for too long. Without `idle` it restarts right away, with `idle` it waits until the screen is dimmed, so nobody sees it. It does nothing in maintenance mode.

| Option | Description |
|---|---|
| `limit` | Memory of Firefox, in RAM and swap, with a unit, e.g. `1500MiB` or `1.5GiB`. Required. |
| `for` | How long the memory has to stay over the limit, default `1h`. |
| `interval` | How often the memory is checked, default `5m`. |
| `cooldown` | Least time between two restarts, default `6h`. |

Every restart is logged at the `info` level. Requires `kiosk`. It can be used with `reboot` or `kiosk.restart`.

Set `limit` a bit above what Firefox normally uses.

## log

Sends logs to Grafana Loki. The journal always gets everything, so `lumen logs` does not change.

| Option | Description |
|---|---|
| `level` | `debug`, `info`, `warn` or `error`. Records from this level up go to Loki, default `info`. |
| `loki.url` | Push endpoint, `http` or `https`. Required. Redirects are not followed. |
| `loki.timeout` | Time to wait for Loki, default `3s`. A record that cannot be sent is only in the journal. |
| `loki.basic_auth` | `username` and `password`. |
| `loki.ca_file` | Certificate of a local CA. |
| `loki.insecure_skip_verify` | `true` accepts any TLS certificate. For testing only. |
| `loki.labels` | Labels added to `job` and `host`. |

Only commands that nobody runs in a terminal are sent: the ones started by the services and timers that `apply` creates. Each line has the labels `job=lumen`, `host` and those of `loki.labels`.

The password is in this file, which the panel user has to read. Let `lumen doctor` check that others cannot:

```bash
sudo chown root:$USER /etc/lumen.yaml
sudo chmod 640 /etc/lumen.yaml
```
