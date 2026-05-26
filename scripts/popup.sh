#!/usr/bin/env bash
set -euo pipefail

PLUGIN_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
PICKER="$PLUGIN_DIR/bin/tmux-url-picker"

if [[ ! -x "$PICKER" ]]; then
    tmux display-message "tmux-url-picker: binary not found. Run 'make' in $PLUGIN_DIR"
    exit 1
fi

if ! command -v fzf &>/dev/null; then
    tmux display-message "tmux-url-picker: fzf is required (brew install fzf)"
    exit 1
fi

# --- Configuration via tmux options ---
scrollback=$(tmux show-option -gqv "@url-picker-scrollback")
scrollback="${scrollback:--500}"

open_cmd=$(tmux show-option -gqv "@url-picker-open-cmd")
if [[ -z "$open_cmd" ]]; then
    case "$(uname -s)" in
        Darwin) open_cmd="open" ;;
        *)      open_cmd="${BROWSER:-xdg-open}" ;;
    esac
fi

copy_cmd=$(tmux show-option -gqv "@url-picker-copy-cmd")
if [[ -z "$copy_cmd" ]]; then
    case "$(uname -s)" in
        Darwin) copy_cmd="pbcopy" ;;
        *)
            if   command -v wl-copy &>/dev/null; then copy_cmd="wl-copy"
            elif command -v xclip  &>/dev/null; then copy_cmd="xclip -selection clipboard"
            elif command -v xsel   &>/dev/null; then copy_cmd="xsel --clipboard --input"
            fi
            ;;
    esac
fi

# --- Capture & extract ---
# -p  print to stdout
# -e  include escape sequences (lets us parse OSC 8 hyperlinks)
# -J  join wrapped lines (so URLs split by line-wrap are reassembled)
# -S  start line (negative = scrollback history)
urls=$(tmux capture-pane -p -e -J -S "$scrollback" 2>/dev/null | "$PICKER")

if [[ -z "$urls" ]]; then
    tmux display-message "No URLs found"
    exit 0
fi

# Most-recent URLs first (bottom of pane → top of list)
urls=$(echo "$urls" | tail -r 2>/dev/null || echo "$urls" | tac 2>/dev/null || echo "$urls")

# --- Write URLs to temp file (avoids pipe/subshell issues with tmux popup) ---
url_file=$(mktemp /tmp/tmux-url-picker.XXXXXX)
trap 'rm -f "$url_file" "${url_file}.sel"' EXIT
printf '%s\n' "$urls" > "$url_file"

# --- Present via fzf inside tmux popup ---
# Using display-popup directly (not fzf-tmux) for opaque background rendering
tmux display-popup -E -w 80% -h 60% -s 'default' -- sh -c "
    fzf --reverse --no-sort \
        --prompt='URL> ' \
        --header='enter: open · ctrl-y: copy · esc: cancel' \
        --preview=\"'$PICKER' --preview {}\" \
        --preview-window='down,40%,wrap' \
        --bind=\"ctrl-y:execute-silent(printf '%s' {} | $copy_cmd)+abort\" \
        < '$url_file' > '${url_file}.sel'
" 2>/dev/null || true

selected=$(cat "${url_file}.sel" 2>/dev/null) || true

if [[ -n "${selected:-}" ]]; then
    $open_cmd "$selected" &>/dev/null &
fi
