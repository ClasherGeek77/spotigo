#!/bin/bash
# Install spotigo on Linux: the binary in ~/.local/bin, an icon, and a desktop entry so "Spotigo" shows up in the
# application menu. Needs Go (see go.mod for the version) and Google Chrome or Chromium.
#
# usage: scripts/install-linux.sh
set -euo pipefail

HERE="$(cd "$(dirname "$0")/.." && pwd)"
GO="${GO:-go}"
BIN_DIR="${HOME}/.local/bin"
ICON_DIR="${HOME}/.local/share/icons/hicolor/256x256/apps"
APP_DIR="${HOME}/.local/share/applications"
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

mkdir -p "$BIN_DIR" "$ICON_DIR" "$APP_DIR"

echo "building spotigo"
(cd "$HERE" && "$GO" build -trimpath -o "$BIN_DIR/spotigo" ./cmd/spotigo)

echo "drawing icon"
(cd "$HERE" && "$GO" run ./tools/icon "$WORK/Spotigo.iconset" >/dev/null)
cp "$WORK/Spotigo.iconset/icon_256x256.png" "$ICON_DIR/spotigo.png"

echo "writing desktop entry"
cat > "$APP_DIR/spotigo.desktop" <<DESKTOP
[Desktop Entry]
Type=Application
Name=Spotigo
Comment=Spotify web player in its own window
Exec=${BIN_DIR}/spotigo run
Icon=spotigo
Terminal=false
Categories=AudioVideo;Audio;Player;
StartupNotify=false
DESKTOP
chmod 644 "$APP_DIR/spotigo.desktop"
command -v update-desktop-database >/dev/null 2>&1 && update-desktop-database "$APP_DIR" || true

echo "fetching the Blockify ad blocker"
"$HERE/scripts/fetch-extension.sh"

if ! command -v xdotool >/dev/null 2>&1 && ! command -v wmctrl >/dev/null 2>&1; then
  echo "note: install xdotool (or wmctrl) so a second click can raise the running window."
fi
echo "done: start it from the application menu or run: spotigo"
