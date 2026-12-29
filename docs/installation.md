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

APT installs Firefox, swayidle, slurp, wlr-randr and wlrctl as dependencies.

## First setup

Run these as the panel user:

```bash
sudo lumen edit
lumen doctor
lumen apply
```

Log in to your page in Firefox once. Lumen uses the default Firefox profile. Without a physical keyboard, keep `hide_keyboard: false` until you have logged in.

## Login screen

After login, e.g. over SSH, the package shows the Lumen logo with the system, address, uptime, memory, disk and temperature. It replaces the Debian kernel line and warranty text, which come back when you uninstall.

## Update

```bash
sudo apt update
sudo apt install --only-upgrade lumen
```

APT may ask whether to replace `/etc/lumen.yaml`. The default answer keeps your file. To keep it without being asked, e.g. in a script:

```bash
sudo apt install --only-upgrade -o Dpkg::Options::=--force-confdef -o Dpkg::Options::=--force-confold lumen
```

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
