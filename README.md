# tmux-url-picker

Press a key, get every URL from your tmux pane in an fzf popup. Pick one to open it. Ctrl-y to copy instead.

It parses OSC 8 hyperlinks (the invisible ones terminals embed behind clickable text), strips ANSI escape sequences so color codes don't break URL matching, and handles the usual annoyances: trailing punctuation, unbalanced parens from markdown/wiki links, deduplication.

## Dependencies

- **fzf** — the picker UI
- **Go 1.21+** — only needed to build

## Install

### TPM

Add to your `.tmux.conf`:

```bash
set -g @plugin 'ryanthedev/tmux-url-picker'
```

Then hit `prefix + I` to install. TPM will clone the repo and the plugin auto-builds on first load if Go is available.

### Manual

```bash
git clone https://github.com/ryanthedev/tmux-url-picker ~/.tmux/plugins/tmux-url-picker
cd ~/.tmux/plugins/tmux-url-picker
make install
```

Add to `.tmux.conf`:

```bash
run-shell ~/.tmux/plugins/tmux-url-picker/url-picker.tmux
```

## Usage

`prefix + u` opens a popup with every URL from your pane and scrollback history, most recent first.

- **Enter** — open the selected URL in your browser
- **Ctrl-y** — copy it to the clipboard
- **Esc** — cancel

The preview pane shows the URL's host, path, HTTP status, and page title (for HTML pages). It fetches with a 3-second timeout, so slow sites won't hang the picker.

## Configuration

All options are tmux server options. Set them in `.tmux.conf` before the plugin loads.

| Option | Default | What it does |
|--------|---------|-------------|
| `@url-picker-key` | `u` | Keybinding (after prefix) |
| `@url-picker-scrollback` | `-500` | How many lines of history to scan. Negative = lines above the visible area |
| `@url-picker-open-cmd` | `open` (macOS) / `xdg-open` (Linux) | Command to open URLs |
| `@url-picker-copy-cmd` | `pbcopy` (macOS) / `wl-copy` or `xclip` (Linux) | Command to copy to clipboard |

Example:

```bash
set -g @url-picker-key "U"
set -g @url-picker-scrollback "-2000"
```

## How it works

The Go binary does one thing: read text from stdin, print URLs to stdout. One per line. The shell script handles everything else (capturing the pane, running fzf, opening/copying the result).

Two-pass extraction: OSC 8 hyperlink targets get pulled out first, then ANSI sequences are stripped and plain-text URLs are matched from what's left. OSC 8 URLs take priority in deduplication, so you get the real link destination even when the display text is something like "PR #123".

## Building

```bash
make build    # compiles to bin/tmux-url-picker
make test     # runs the test suite
make clean    # removes bin/
```
