<p align="center">
  <img src="docs/images/lumen-logo.svg" alt="Lumen — Light up your panel." width="360">
</p>

[![license](https://img.shields.io/badge/license-PolyForm_Noncommercial-blue)](LICENSE)
![linux](https://img.shields.io/badge/os-Linux-green)
![language](https://img.shields.io/badge/language-Go_1.27.5-blue)

A small command-line tool for kiosk panels, written in Go.

**Lumen runs Firefox in kiosk mode on a Wayland desktop and manages the screen, so you do not have to remember the Linux commands behind it.**

It is not a daemon. It runs a command and exits. The long running work is done by systemd and swayidle.

## Installation

Raspberry Pi OS 64-bit (Trixie), Debian 13:

```bash
curl -fsSL https://miklakapi.github.io/lumen/install.sh | sudo bash
```

Then, as the panel user:

```bash
sudo lumen edit     # set the address of your page
lumen doctor        # check the system
lumen apply         # start the panel
```

## Documentation

- [Installation](docs/installation.md)
- [Configuration](docs/configuration.md)
- [Command-line interface](docs/cli.md)

## Features

- Firefox in kiosk mode as a systemd user service
- Screen dimming after inactivity, wake up on a touch that does not click anything
- Backlight brightness and screen on/off
- Screen resolution and rotation
- On-screen keyboard can be turned off
- Maintenance mode, which survives a reboot
- Nightly reboot of the system or of just the browser
- Restart of the browser when it uses too much memory
- Logs sent to Grafana Loki
- Check that the browser is really on the screen
- Status as JSON and stable exit codes
- Login screen with the state of the machine
- Works from the desktop, SSH and system services

## Technologies

- Go 1.27.5
- systemd user services
- swayidle, slurp, wlr-randr, wlrctl
