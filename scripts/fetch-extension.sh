#!/bin/bash
# Fetch the Blockify ad blocker from upstream at a pinned commit and apply spotigo's small hardening patch.
# spotigo does not redistribute Blockify; this downloads it from its own repository.
#
# usage: scripts/fetch-extension.sh [target folder, default ${SPOTIGO_HOME:-~/.spotigo}/extension]
# env:   BLOCKIFY_REPO  where to clone from (default: upstream on GitHub; a local path works for offline use)
set -euo pipefail

HERE="$(cd "$(dirname "$0")/.." && pwd)"
UPSTREAM="${BLOCKIFY_REPO:-https://github.com/dhanur2/spotify-ad-blocker-extension-blockify.git}"
COMMIT="14308602c93ed2974190bbeca38f0edb3b90b493"
PATCH="$HERE/patches/blockify-spotify-only.patch"
TARGET="${1:-${SPOTIGO_HOME:-$HOME/.spotigo}/extension}"
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

echo "fetching Blockify ${COMMIT:0:7} from $UPSTREAM"
git clone --quiet --no-checkout "$UPSTREAM" "$WORK/src"
git -C "$WORK/src" checkout --quiet "$COMMIT"

echo "applying patches/blockify-spotify-only.patch"
git -C "$WORK/src" apply --check "$PATCH"
git -C "$WORK/src" apply "$PATCH"

rm -rf "$TARGET"
mkdir -p "$TARGET"
tar -C "$WORK/src" --exclude=.git --exclude=.github -cf - . | tar -x -C "$TARGET"
echo "extension ready in $TARGET"
