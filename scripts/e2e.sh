#!/bin/bash
# End-to-end check of the ad blocker: the real extension (pinned Blockify + our patch) in a real headless Chrome,
# against a mock of open.spotify.com that has a controlling service worker, a dealer websocket and ad audio.
# It fails when ads would get stuck: hooks injected too late, redirects Chrome refuses, ad ids never detected.
#
# usage: scripts/e2e.sh
# env:   SPOTIGO_E2E_CHROME  Chrome executable to use (default: the one rod finds on this system)
#        BLOCKIFY_REPO       where fetch-extension.sh clones Blockify from (a local path works offline)
set -euo pipefail

HERE="$(cd "$(dirname "$0")/.." && pwd)"
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

"$HERE/scripts/fetch-extension.sh" "$WORK/extension"
cd "$HERE"
SPOTIGO_E2E_EXTENSION="$WORK/extension" go test -tags e2e -count=1 -v ./test/e2e
