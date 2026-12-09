#!/usr/bin/env bash
# install.sh - install the Pigeon binary from GitHub releases (Linux and macOS).
#
# One-liner:
#   curl -fsSL https://raw.githubusercontent.com/mars-base/pigeon/main/scripts/install.sh | bash
#
# Piped usage passes no arguments; for options append `-s -- <flags>`:
#   curl -fsSL .../install.sh | bash -s -- --version v0.1.0 --prefix ~/.local/bin
#
# Options:
#   --version vX.Y.Z   install a specific release tag (default: latest release)
#   --prefix DIR       install directory (default: /usr/local/bin with sudo,
#                      otherwise ~/.local/bin)
#   --no-sudo          never use sudo
set -euo pipefail

REPO="mars-base/pigeon"
BIN="pigeon"

if [ -t 1 ]; then
  c_info=$'\033[1;34m'; c_warn=$'\033[1;33m'; c_err=$'\033[1;31m'; c_off=$'\033[0m'
else
  c_info=""; c_warn=""; c_err=""; c_off=""
fi
info() { printf '%s==>%s %s\n' "$c_info" "$c_off" "$*"; }
warn() { printf '%swarning:%s %s\n' "$c_warn" "$c_off" "$*" >&2; }
die()  { printf '%serror:%s %s\n' "$c_err" "$c_off" "$*" >&2; exit 1; }

usage() {
  cat <<'EOF'
install.sh - install the Pigeon binary from GitHub releases (Linux and macOS).

Options:
  --version vX.Y.Z   install a specific release tag (default: latest release)
  --prefix DIR       install directory (default: /usr/local/bin with sudo,
                     otherwise ~/.local/bin)
  --no-sudo          never use sudo
  -h, --help         show this help
EOF
}

VERSION=""
PREFIX=""
USE_SUDO=auto
while [ $# -gt 0 ]; do
  case "$1" in
    --version) VERSION="${2:?--version requires a value}"; shift 2 ;;
    --version=*) VERSION="${1#*=}"; shift ;;
    --prefix) PREFIX="${2:?--prefix requires a value}"; shift 2 ;;
    --prefix=*) PREFIX="${1#*=}"; shift ;;
    --no-sudo) USE_SUDO=no; shift ;;
    -h|--help) usage; exit 0 ;;
    *) die "unknown option: $1 (see --help)" ;;
  esac
done

case "$(uname -s)" in
  Linux) GOOS=linux ;;
  Darwin) GOOS=darwin ;;
  *) die "unsupported OS $(uname -s) - download a binary from https://github.com/${REPO}/releases or build from source: go install github.com/${REPO}/cmd/pigeon@latest" ;;
esac
case "$(uname -m)" in
  x86_64 | amd64) ARCH=amd64 ;;
  aarch64 | arm64) ARCH=arm64 ;;
  *) die "unsupported architecture: $(uname -m) (need x86_64 or aarch64)" ;;
esac

# An x86_64 shell on Apple Silicon (Rosetta, or an inherited Intel Homebrew
# PATH) reports x86_64 even though the machine is arm64. The Intel binary
# would run under translation, and the cross-compiled darwin/amd64 build
# carries no code signature, so prefer the native arm64 one. The sysctl key
# exists only on Apple Silicon; a missing one means a genuine Intel Mac.
if [ "$GOOS" = darwin ] && [ "$ARCH" = amd64 ] &&
   [ "$(sysctl -n sysctl.proc_translated 2>/dev/null || true)" = 1 ]; then
  info "Rosetta shell on Apple Silicon - installing the arm64 build"
  ARCH=arm64
fi

api_get() {
  if [ -n "${GITHUB_TOKEN:-}" ]; then
    curl -fsSL -H "Authorization: Bearer ${GITHUB_TOKEN}" "$@"
  else
    curl -fsSL "$@"
  fi
}

if [ -z "$VERSION" ]; then
  info "looking up the latest release"
  # The API is rate-limited per IP, and the unauthenticated quota is easy to
  # exhaust on a shared or corporate network. github.com/releases/latest
  # redirects to the newest tag and is not rate-limited, so try it first and
  # keep the API as the fallback. The result must look like a tag before it is
  # used: a proxy or captive portal can answer 200 with an unrelated page.
  VERSION="$(curl -fsSLI -o /dev/null -w '%{url_effective}' \
    "https://github.com/${REPO}/releases/latest" 2>/dev/null |
    sed -n 's|.*/releases/tag/\(v[0-9][^/]*\)$|\1|p' | head -n1)"
  if [ -z "$VERSION" ]; then
    RESP="$(api_get "https://api.github.com/repos/${REPO}/releases/latest" 2>/dev/null || true)"
    VERSION="$(printf '%s\n' "$RESP" | sed -n 's/.*"tag_name": *"\([^"]*\)".*/\1/p' | head -n1)"
  fi
  [ -n "$VERSION" ] ||
    die "could not determine the latest release; pass --version vX.Y.Z, or build from source: go install github.com/${REPO}/cmd/pigeon@latest"
fi

ASSET="${BIN}-${VERSION}-${GOOS}-${ARCH}"
URL="https://github.com/${REPO}/releases/download/${VERSION}/${ASSET}"

TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

info "downloading ${URL}"
curl -fL --retry 3 --proto '=https' -o "$TMP/$BIN" "$URL" ||
  die "download failed - check that release ${VERSION} has a ${ASSET} asset (build from source: go install github.com/${REPO}/cmd/pigeon@latest)"
chmod +x "$TMP/$BIN"

# Run it before installing: a wrong-arch or corrupt download would otherwise
# land in DIR and only fail on the closing `pigeon version`, leaving a broken
# binary behind with no usable error.
if ! "$TMP/$BIN" version >/dev/null 2>&1; then
  die "the downloaded ${ASSET} does not run on this machine; reinstall with --version, or build from source: go install github.com/${REPO}/cmd/pigeon@latest"
fi

DIR=""
if [ -n "$PREFIX" ]; then
  DIR="$PREFIX"
elif [ -w /usr/local/bin ]; then
  DIR=/usr/local/bin
elif [ "$USE_SUDO" != no ] && command -v sudo >/dev/null 2>&1; then
  DIR=/usr/local/bin
else
  DIR="$HOME/.local/bin"
fi

if ! mkdir -p "$DIR" 2>/dev/null || ! install -m 0755 "$TMP/$BIN" "$DIR/$BIN" 2>/dev/null; then
  if [ "$USE_SUDO" != no ] && command -v sudo >/dev/null 2>&1; then
    sudo mkdir -p "$DIR"
    sudo install -m 0755 "$TMP/$BIN" "$DIR/$BIN"
  else
    die "cannot write to ${DIR}; retry with --prefix \"\$HOME/.local/bin\""
  fi
fi

case ":${PATH}:" in
  *":${DIR}:"*) ;;
  *) warn "${DIR} is not in PATH; add it to your shell profile: export PATH=\"${DIR}:\$PATH\"" ;;
esac

info "installed $("$DIR/$BIN" version) to ${DIR}/${BIN}"