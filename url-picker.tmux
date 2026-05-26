#!/usr/bin/env bash

CURRENT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

default_key="u"
key=$(tmux show-option -gqv "@url-picker-key")
key="${key:-$default_key}"

if [[ ! -x "$CURRENT_DIR/bin/tmux-url-picker" ]]; then
    "$CURRENT_DIR/scripts/install.sh" || {
        tmux display-message "tmux-url-picker: install failed. See https://github.com/ryanthedev/tmux-url-picker#install"
        exit 1
    }
fi

tmux bind-key "$key" run-shell -b "$CURRENT_DIR/scripts/popup.sh"
