#!/usr/bin/env bash
set -euo pipefail

if [ "$(id -u)" -ne 0 ]; then
  echo 'Run this installer with sudo bash.' >&2
  exit 1
fi
for command in apt-get dpkg curl; do
  command -v "$command" >/dev/null || { echo "Required command: $command" >&2; exit 1; }
done
arch="$(dpkg --print-architecture)"
case "$arch" in
  amd64|arm64) ;;
  *) echo "Unsupported architecture: $arch (supported: amd64, arm64)." >&2; exit 1 ;;
esac

repository='https://miklakapi.github.io/lumen'
temporary="$(mktemp -d)"
trap 'rm -rf "$temporary"' EXIT

curl -fsSL "$repository/lumen.asc" -o "$temporary/lumen.asc"
printf 'deb [arch=%s signed-by=/etc/apt/keyrings/lumen.asc] %s stable main\n' \
  "$arch" "$repository" > "$temporary/lumen.list"
install -d -m 0755 /etc/apt/keyrings
install -m 0644 "$temporary/lumen.asc" /etc/apt/keyrings/lumen.asc
install -m 0644 "$temporary/lumen.list" /etc/apt/sources.list.d/lumen.list

apt-get update
apt-get -o Dpkg::Options::=--force-confdef -o Dpkg::Options::=--force-confold \
  install -y lumen </dev/null

printf '\nLumen is installed. Updates: sudo apt update && sudo apt upgrade\n'
printf 'First setup: https://github.com/Miklakapi/lumen/blob/master/docs/installation.md\n'
