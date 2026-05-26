#!/usr/bin/env bash
set -euo pipefail

PLUGIN_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BINARY="$PLUGIN_DIR/bin/tmux-url-picker"
REPO="ryanthedev/tmux-url-picker"

if [[ -x "$BINARY" ]]; then
    exit 0
fi

get_platform() {
    local os arch
    os="$(uname -s | tr '[:upper:]' '[:lower:]')"
    arch="$(uname -m)"

    case "$os" in
        darwin) os="darwin" ;;
        linux)  os="linux" ;;
        *)
            echo "unsupported OS: $os" >&2
            return 1
            ;;
    esac

    case "$arch" in
        x86_64|amd64)  arch="amd64" ;;
        arm64|aarch64) arch="arm64" ;;
        *)
            echo "unsupported architecture: $arch" >&2
            return 1
            ;;
    esac

    echo "${os}-${arch}"
}

download_binary() {
    local platform="$1"
    local asset="tmux-url-picker-${platform}.tar.gz"
    local url

    url=$(curl -sfL "https://api.github.com/repos/${REPO}/releases/latest" \
        | grep "browser_download_url.*${asset}" \
        | cut -d '"' -f 4)

    if [[ -z "$url" ]]; then
        return 1
    fi

    mkdir -p "$PLUGIN_DIR/bin"
    curl -sfL "$url" | tar -xzf - -C "$PLUGIN_DIR/bin"
    mv "$PLUGIN_DIR/bin/tmux-url-picker-${platform}" "$BINARY"
    chmod +x "$BINARY"
}

build_from_source() {
    if ! command -v go &>/dev/null; then
        return 1
    fi
    mkdir -p "$PLUGIN_DIR/bin"
    (cd "$PLUGIN_DIR" && go build -o "$BINARY" .)
}

platform=$(get_platform 2>/dev/null) || platform=""

if [[ -n "$platform" ]] && download_binary "$platform" 2>/dev/null; then
    exit 0
fi

if build_from_source 2>/dev/null; then
    exit 0
fi

echo "tmux-url-picker: could not install. Install Go (https://go.dev) or download a release from https://github.com/${REPO}/releases" >&2
exit 1
