#!/usr/bin/env bash
set -euo pipefail

REPO="spqw/llmuserbenchmark.com"
BIN_BASENAME="llm-bench"
INSTALL_DIR="/usr/local/bin"

if [[ "$(uname -s)" != "Darwin" ]]; then
  echo "This installer currently supports macOS only." >&2
  exit 1
fi

arch="$(uname -m)"
case "$arch" in
  arm64)
    asset="${BIN_BASENAME}-darwin-arm64"
    ;;
  x86_64)
    asset="${BIN_BASENAME}-darwin-amd64"
    ;;
  *)
    echo "Unsupported architecture: $arch" >&2
    exit 1
    ;;
esac

release_url="https://github.com/${REPO}/releases/latest/download/${asset}"

tmp_file="$(mktemp)"
trap 'rm -f "$tmp_file"' EXIT

curl -fsSL "$release_url" -o "$tmp_file"
chmod +x "$tmp_file"

if [[ -w "$INSTALL_DIR" ]]; then
  mv "$tmp_file" "${INSTALL_DIR}/${BIN_BASENAME}"
else
  sudo mv "$tmp_file" "${INSTALL_DIR}/${BIN_BASENAME}"
fi

echo "Installed ${BIN_BASENAME} to ${INSTALL_DIR}/${BIN_BASENAME}"
echo "Run: llm-bench --duration 5m"
