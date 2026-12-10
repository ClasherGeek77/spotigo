#!/bin/bash
# Build Spotigo.app: an APFS clone of the installed Chrome, rebranded so macOS shows "Spotigo" and our icon in the
# Dock/Launchpad/Cmd-Tab, launched through the Go launcher. Nothing in /Applications is modified.
#
# Why it is built this way (see BACKLOG / SKILL notes):
#  * Widevine host verification covers only "Google Chrome Framework" and libwidevinecdm.dylib, so those two files
#    are never touched (checked at the end with cmp).
#  * Any Info.plist edit makes macOS SIGKILL Chrome's own signature (it binds Info.plist and carries restricted
#    entitlements from Google's provisioning profile), so the outer executables are re-signed ad hoc with the
#    non-restricted entitlements only. Everything nested stays Google-signed.
#
# The ad-blocker is copied into the app from ~/.spotigo/extension (fetched by scripts/fetch-extension.sh when missing),
# so the finished app needs no checkout.
#
# usage: scripts/build-app.sh [destination, default ~/Applications/Spotigo.app]
set -euo pipefail

HERE="$(cd "$(dirname "$0")/.." && pwd)"
APP="${1:-$HOME/Applications/Spotigo.app}"
CHROME_APP="${CHROME_APP:-/Applications/Google Chrome.app}"
EXTENSION_SRC="${EXTENSION_SRC:-${SPOTIGO_HOME:-$HOME/.spotigo}/extension}"
GO="${GO:-go}"
LSREGISTER=/System/Library/Frameworks/CoreServices.framework/Frameworks/LaunchServices.framework/Support/lsregister
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

[ -d "$CHROME_APP" ] || { echo "Chrome not found at $CHROME_APP" >&2; exit 1; }
if [ ! -f "$EXTENSION_SRC/manifest.json" ]; then
  echo "no ad-blocker extension at $EXTENSION_SRC, fetching it"
  "$HERE/scripts/fetch-extension.sh" "$EXTENSION_SRC"
fi
if pgrep -f "Spotigo.app/Contents/MacOS" >/dev/null; then
  echo "Spotigo is running: close it first" >&2
  exit 1
fi

echo "building launcher"
(cd "$HERE" && GOFLAGS=-mod=mod GOTOOLCHAIN=local "$GO" build -o "$WORK/Spotigo" ./cmd/spotigo)

echo "drawing icon"
(cd "$HERE" && GOFLAGS=-mod=mod GOTOOLCHAIN=local "$GO" run ./tools/icon "$WORK/Spotigo.iconset" >/dev/null)
iconutil -c icns "$WORK/Spotigo.iconset" -o "$WORK/Spotigo.icns"

echo "building the Dock-click fix (macos/reopenguard)"
REOPEN_GUARD="$WORK/libspotigo_reopenguard.dylib"
if command -v clang >/dev/null 2>&1; then
  clang -dynamiclib -fobjc-arc -arch "$(uname -m)" -mmacosx-version-min=10.15 -framework Cocoa \
    -install_name @rpath/libspotigo_reopenguard.dylib -o "$REOPEN_GUARD" "$HERE/macos/reopenguard/reopenguard.m"
else
  echo "clang not found: a Dock click on the running app will open a stray window (install the Xcode CLT)" >&2
fi

echo "cloning Chrome (APFS copy-on-write, no extra disk) -> $APP"
rm -rf "$APP"
mkdir -p "$(dirname "$APP")"
cp -c -R "$CHROME_APP" "$APP"
xattr -cr "$APP"

echo "rebranding"
cp "$WORK/Spotigo.icns" "$APP/Contents/Resources/app.icns"
rm -f "$APP/Contents/embedded.provisionprofile"
rm -rf "$APP/Contents/Library"
rm -rf "$APP"/Contents/Frameworks/*.framework/Versions/*/Helpers/GoogleUpdater.app
cp "$WORK/Spotigo" "$APP/Contents/MacOS/Spotigo"
if [ -f "$REOPEN_GUARD" ]; then
  cp "$REOPEN_GUARD" "$APP/Contents/Frameworks/libspotigo_reopenguard.dylib"
fi
mkdir -p "$APP/Contents/Resources/extension"
tar -C "$EXTENSION_SRC" --exclude=_metadata -cf - . | tar -x -C "$APP/Contents/Resources/extension"

python3 - "$APP/Contents/Info.plist" <<'PY'
import plistlib
import sys

path = sys.argv[1]
with open(path, "rb") as handle:
    info = plistlib.load(handle)
info["CFBundleName"] = "Spotigo"
info["CFBundleDisplayName"] = "Spotigo"
info["CFBundleIdentifier"] = "local.spotigo"
info["CFBundleExecutable"] = "Spotigo"
info["CFBundleShortVersionString"] = "1.0"
info["CFBundleVersion"] = "1"
info["LSHasLocalizedDisplayName"] = False
info["LSApplicationCategoryType"] = "public.app-category.music"
for key in [k for k in info if k.startswith("KS")]:
    del info[key]
info.pop("CFBundleGetInfoString", None)
with open(path, "wb") as handle:
    plistlib.dump(info, handle)
PY

echo "signing (outer executables only, ad hoc, restricted entitlements dropped)"
codesign -d --entitlements :- "$CHROME_APP" 2>/dev/null > "$WORK/ent-full.plist"
python3 - "$WORK/ent-full.plist" "$WORK/ent.plist" <<'PY'
import plistlib
import sys

with open(sys.argv[1], "rb") as handle:
    full = plistlib.load(handle)
restricted = (
    "com.apple.application-identifier",
    "com.apple.developer.associated-domains.applinks.read-write",
    "com.apple.developer.web-browser.public-key-credential",
    "com.apple.developer.team-identifier",
    "keychain-access-groups",
)
reduced = {key: value for key, value in full.items() if key not in restricted}
with open(sys.argv[2], "wb") as handle:
    plistlib.dump(reduced, handle)
PY
if [ -f "$APP/Contents/Frameworks/libspotigo_reopenguard.dylib" ]; then
  codesign --force --sign - "$APP/Contents/Frameworks/libspotigo_reopenguard.dylib" 2>&1 | tail -1
fi
codesign --force --sign - --entitlements "$WORK/ent.plist" "$APP/Contents/MacOS/Google Chrome" 2>&1 | tail -1
codesign --force --sign - "$APP/Contents/MacOS/Spotigo" 2>&1 | tail -1
codesign --force --sign - "$APP" 2>&1 | tail -1

echo "checking Widevine-covered files are byte-identical to the original"
FW="Contents/Frameworks/Google Chrome Framework.framework/Versions"
VERSION="$(ls "$CHROME_APP/$FW" | grep -v Current | head -1)"
cmp "$CHROME_APP/$FW/$VERSION/Google Chrome Framework" "$APP/$FW/$VERSION/Google Chrome Framework"
cmp "$CHROME_APP/$FW/$VERSION/Libraries/WidevineCdm/_platform_specific/mac_x64/libwidevinecdm.dylib" \
    "$APP/$FW/$VERSION/Libraries/WidevineCdm/_platform_specific/mac_x64/libwidevinecdm.dylib"

"$LSREGISTER" -f "$APP"
touch "$APP"
echo "done: $APP ($(du -sh "$APP" | cut -f1) apparent, clone shares blocks with the original)"
