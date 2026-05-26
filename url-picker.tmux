#!/usr/bin/env bash

CURRENT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

default_key="u"
key=$(tmux show-option -gqv "@url-picker-key")
key="${key:-$default_key}"

if [[ ! -x "$CURRENT_DIR/bin/tmux-url-picker" ]]; then
    if command -v go &>/dev/null; then
        mkdir -p "$CURRENT_DIR/bin"
        (cd "$CURRENT_DIR" && go build -o bin/tmux-url-picker . 2>&1) || {
            tmux display-message "tmux-url-picker: build failed. Run 'make' in $CURRENT_DIR"
            exit 1
        }
    else
        tmux display-message "tmux-url-picker: binary not found. Install Go or run 'make' in $CURRENT_DIR"
        exit 1
    fi
fi

tmux bind-key "$key" run-shell -b "$CURRENT_DIR/scripts/popup.sh"
