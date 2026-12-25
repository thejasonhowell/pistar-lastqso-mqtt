#!/bin/sh
set -eu
umask 077
cd "$(dirname "$0")"
python3 -c 'import sys; sys.exit(0 if sys.version_info >= (3,10) else "Python 3.10 or newer required")'
dest="${HOME:?}/lastqso"
if [ -L "$dest" ] || [ -d "$dest" ]; then
    echo "Refusing to replace a link or directory at $dest" >&2
    exit 1
fi
tmp=$(mktemp "$HOME/.lastqso-install.XXXXXX")
trap 'unlink "$tmp"' EXIT
cp lastqso "$tmp"
chmod 700 "$tmp"
python3 "$tmp" --version
if [ -f "$dest" ]; then
    backup=$(mktemp "$HOME/lastqso.backup.XXXXXX")
    cp -p "$dest" "$backup"
    echo "Backup saved to $backup"
fi
mv "$tmp" "$dest"
trap - EXIT
echo 'Installed. Try ~/lastqso --demo'
command -v mosquitto_sub >/dev/null || echo 'Live mode needs mosquitto_sub (Alpine package mosquitto-clients).' >&2
