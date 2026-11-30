#!/bin/sh
# Kiosk CLI POSIX installer (macOS & Linux)
# Usage:
#   curl --proto '=https' --tlsv1.2 -LsSf https://github.com/du0wen/kiosk/releases/latest/download/kiosk-cli-installer.sh | sh
set -eu

REPO="${KIOSK_GITHUB_REPO:-du0wen/kiosk}"
INSTALL_DIR="${KIOSK_INSTALL_DIR:-$HOME/.local/bin}"
BASE_URL="${KIOSK_RELEASE_BASE_URL:-https://github.com/${REPO}/releases/download}"

detect_os() {
  uname_s="$(uname -s)"
  case "${uname_s}" in
    Darwin) echo "darwin" ;;
    Linux)  echo "linux" ;;
    *)
      echo "Error: unsupported OS '${uname_s}' (use Windows PowerShell installer on Windows)." >&2
      exit 1
      ;;
  esac
}

detect_arch() {
  uname_m="$(uname -m)"
  case "${uname_m}" in
    x86_64|amd64)  echo "amd64" ;;
    arm64|aarch64) echo "arm64" ;;
    *)
      echo "Error: unsupported CPU architecture '${uname_m}'." >&2
      exit 1
      ;;
  esac
}

resolve_tag() {
  if [ -n "${KIOSK_VERSION:-}" ]; then
    case "${KIOSK_VERSION}" in
      v*) echo "${KIOSK_VERSION}" ;;
      *)  echo "v${KIOSK_VERSION}" ;;
    esac
    return
  fi
  latest_json="$(curl --proto '=https' --tlsv1.2 -fsSL "https://api.github.com/repos/${REPO}/releases/latest")"
  tag="$(printf '%s' "${latest_json}" | sed -n 's/.*"tag_name":[[:space:]]*"\([^"]*\)".*/\1/p' | head -n 1)"
  if [ -z "${tag}" ]; then
    echo "Error: failed to resolve latest release tag from GitHub." >&2
    exit 1
  fi
  echo "${tag}"
}

sha256_file() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | awk '{print $1}'
  elif command -v shasum >/dev/null 2>&1; then
    shasum -a 256 "$1" | awk '{print $1}'
  else
    echo "Error: neither sha256sum nor shasum found to verify archive integrity." >&2
    exit 1
  fi
}

OS="$(detect_os)"
ARCH="$(detect_arch)"
TAG="$(resolve_tag)"
VER="${TAG#v}"
ASSET="kiosk_${VER}_${OS}_${ARCH}.tar.gz"

TMP_DIR="$(mktemp -d)"
trap 'rm -rf "${TMP_DIR}"' EXIT INT TERM

curl -fsSL "${BASE_URL}/${TAG}/${ASSET}" -o "${TMP_DIR}/${ASSET}"
curl -fsSL "${BASE_URL}/${TAG}/checksums.txt" -o "${TMP_DIR}/checksums.txt"

EXPECTED_SHA="$(awk -v asset="${ASSET}" '$2 == asset || $2 == ("*" asset) { print tolower($1); exit }' "${TMP_DIR}/checksums.txt")"
if [ -z "${EXPECTED_SHA}" ]; then
  echo "Error: ${ASSET} not found in checksums.txt" >&2
  exit 1
fi

ACTUAL_SHA="$(sha256_file "${TMP_DIR}/${ASSET}" | tr '[:upper:]' '[:lower:]')"
if [ "${ACTUAL_SHA}" != "${EXPECTED_SHA}" ]; then
  echo "Error: SHA-256 mismatch for ${ASSET} (expected ${EXPECTED_SHA}, got ${ACTUAL_SHA})" >&2
  exit 1
fi

tar -xzf "${TMP_DIR}/${ASSET}" -C "${TMP_DIR}"
mkdir -p "${INSTALL_DIR}"
install -m 0755 "${TMP_DIR}/kiosk" "${INSTALL_DIR}/kiosk"

echo "Installed kiosk ${TAG} to ${INSTALL_DIR}/kiosk"
case ":${PATH}:" in
  *":${INSTALL_DIR}:"*) ;;
  *)
    echo "Add ${INSTALL_DIR} to your PATH:"
    echo "  export PATH=\"${INSTALL_DIR}:\$PATH\""
    ;;
esac
