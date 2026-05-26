# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this is

A tmux plugin that extracts URLs from the visible pane (plus scrollback) and presents them in an fzf popup for opening or copying. Written in Go for the URL extraction, with shell scripts for tmux integration.

## Commands

```bash
make build       # Build binary to bin/tmux-url-picker
make test        # Run all tests (go test -v -count=1 ./...)
make install     # Build + chmod scripts
make clean       # Remove bin/

go test -v -run TestPlainURLs ./...   # Run a single test
```

## Architecture

Single-file Go program (`main.go`) with three modes:
- **Default (stdin pipe)**: Reads pane content from stdin, extracts URLs, prints one per line. Used by `scripts/popup.sh` which pipes `tmux capture-pane` output into it.
- **`--preview URL`**: Fetches a URL and prints metadata (host, path, status, HTML title). Used as the fzf preview command.
- **`--version` / `--help`**: Info flags.

**URL extraction pipeline** (`extractURLs`):
1. Extract OSC 8 hyperlink targets first (these get priority in dedup)
2. Strip all ANSI escape sequences from input
3. Match plain-text `http(s)://` URLs from cleaned text
4. Deduplicate, trim trailing punctuation, balance unmatched parens/braces

**tmux integration**:
- `url-picker.tmux` — TPM entry point. Auto-builds if Go is available. Binds a key (default `u`, configurable via `@url-picker-key`).
- `scripts/popup.sh` — Captures pane with escape sequences (`-e`) and joined wrapped lines (`-J`), pipes through the binary, reverses order (most recent first), presents in `tmux display-popup` with fzf. Enter opens, ctrl-y copies.

**Configurable tmux options**: `@url-picker-key`, `@url-picker-scrollback` (default -500), `@url-picker-open-cmd`, `@url-picker-copy-cmd`.

## Dependencies

- Runtime: `fzf` (required), `tmux` (obviously)
- Build: Go 1.21+
- No Go dependencies beyond stdlib
