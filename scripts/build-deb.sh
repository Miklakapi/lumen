#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

usage='Usage: build-deb.sh VERSION ARCH BINARY'
version="${1:?$usage}"
arch="${2:?$usage}"
binary="${3:?$usage}"

root="$(mktemp -d)"
trap 'rm -rf "$root"' EXIT
chmod 755 "$root"

install -d "$root/DEBIAN"
install -D -m 0755 "$binary" "$root/usr/bin/lumen"
install -D -m 0644 packaging/debian/lumen.yaml "$root/etc/lumen.yaml"
install -D -m 0644 packaging/debian/90-lumen-backlight.rules "$root/usr/lib/udev/rules.d/90-lumen-backlight.rules"
install -D -m 0755 packaging/debian/motd "$root/etc/update-motd.d/20-lumen"
install -D -m 0644 packaging/completions/lumen.bash "$root/usr/share/bash-completion/completions/lumen"
install -D -m 0644 packaging/completions/_lumen "$root/usr/share/zsh/vendor-completions/_lumen"
install -D -m 0644 LICENSE "$root/usr/share/doc/lumen/copyright"
[ ! -f dist/THIRD_PARTY_NOTICES.txt ] || cat dist/THIRD_PARTY_NOTICES.txt >> "$root/usr/share/doc/lumen/copyright"
install -m 0755 packaging/debian/postinst packaging/debian/prerm "$root/DEBIAN/"
printf '/etc/lumen.yaml\n' > "$root/DEBIAN/conffiles"

cat > "$root/DEBIAN/control" <<CONTROL
Package: lumen
Version: $version
Architecture: $arch
Maintainer: Kacper Miklaszewski <Miklakapi@users.noreply.github.com>
Section: utils
Priority: optional
Depends: firefox | firefox-esr, swayidle, slurp, wlr-randr, wlrctl, systemd
Recommends: bash-completion, nano
Homepage: https://github.com/Miklakapi/lumen
Description: Kiosk panel management for Wayland
 Runs Firefox in kiosk mode with screen dimming and a maintenance mode.
CONTROL

mkdir -p dist
dpkg-deb --root-owner-group --build "$root" "dist/lumen_${version}_${arch}.deb"
