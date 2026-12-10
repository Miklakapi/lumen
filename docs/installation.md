# Installation

## Requirements

- Raspberry Pi OS 64-bit (Trixie) or Debian 13, AMD64 or ARM64
- a Wayland desktop with automatic login (`sudo raspi-config`)
- the panel user in the `video` group (backlight) and in the `adm` group (logs)

Raspberry Pi OS meets all of them by default.

## Install

```bash
curl -fsSL https://miklakapi.github.io/lumen/install.sh | sudo bash
```

Or install a downloaded package:

```bash
sudo apt install ./lumen_<version>_arm64.deb
```

APT installs Firefox, swayidle, wlr-randr and wlrctl as dependencies.

## First setup

Run these as the panel user:

```bash
sudo lumen edit
lumen doctor
lumen apply
```

Log in to your page in Firefox once. Lumen uses the default Firefox profile.

## Moving from a manual setup

If the panel was set up by hand, `lumen doctor` reports the old files.

```bash
lumen migrate
sudo reboot          # closes the old Firefox and swayidle
lumen apply
```

`migrate` moves these files to `~/.local/state/lumen/old-setup`:

- `~/.config/autostart/firefox-kiosk.desktop`
- `~/.config/autostart/screen-idle.desktop`
- `~/.config/systemd/user/restart-firefox-kiosk.timer` and `.service`
- `~/.screen-idle.sh`, `~/.reboot-system.sh`

A `sudoers` rule added for the old reboot script is not removed.
Delete it with `sudo visudo`.

## Uninstall

```bash
lumen remove              # as the panel user
sudo apt purge lumen
```

## Build

```bash
make build
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o ./bin/lumen ./cmd/lumen
bash scripts/build-deb.sh 0.0.1~dev arm64 ./bin/lumen   # on Linux
```
