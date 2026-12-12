#!/usr/bin/env bash
# Download a pinned OpenTofu release and verify its checksum.
set -euo pipefail
VERSION="${1:?usage: install-tofu.sh <version> <dest-dir>}"
DEST="${2:?usage: install-tofu.sh <version> <dest-dir>}"
TMP="$(mktemp -d)"
BASE="https://github.com/opentofu/opentofu/releases/download/v${VERSION}"
ZIP="tofu_${VERSION}_linux_amd64.zip"
curl -fsSL -o "$TMP/$ZIP" "$BASE/$ZIP"
curl -fsSL -o "$TMP/SUMS" "$BASE/tofu_${VERSION}_SHA256SUMS"
(cd "$TMP" && grep " $ZIP\$" SUMS | sha256sum -c -)
mkdir -p "$DEST"
unzip -o -q "$TMP/$ZIP" tofu -d "$DEST"
"$DEST/tofu" version
