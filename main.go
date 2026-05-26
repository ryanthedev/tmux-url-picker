package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"
)

var (
	// OSC 8 hyperlinks: ESC]8;params;uriST where ST = ESC\ or BEL
	osc8Re = regexp.MustCompile("\x1b\\]8;[^;]*;([^\x1b\x07]+?)(?:\x1b\\\\|\x07)")

	// Plain-text URLs (backslash excluded — not valid in HTTP URLs, and prevents
	// literal \x1b / \x07 text from shell prompts being gobbled into URLs)
	urlRe = regexp.MustCompile("https?://[^\\s<>{}\\[\\]\"'`\\\\\x00-\x1f\x7f]+")

	// ANSI escape sequences (CSI, OSC, charset, single-char)
	ansiRe = regexp.MustCompile("\x1b(?:\\[[^A-Za-z@]*[A-Za-z@]|\\][^\x07\x1b]*(?:\x07|\x1b\\\\)|[()][A-B0-2]|[78DEHM=>Nc])")

	// Trailing punctuation that's never part of a URL (parens handled by balanceParens)
	trailingRe = regexp.MustCompile("[.,;:!?'\">]+$")

	// HTML <title> for preview
	titleRe = regexp.MustCompile("(?i)<title[^>]*>\\s*([^<]+?)\\s*</title>")
)

func extractURLs(input string) []string {
	seen := make(map[string]bool)
	var urls []string

	add := func(raw string) {
		u := strings.TrimSpace(raw)
		u = trailingRe.ReplaceAllString(u, "")
		u = balanceParens(u)
		if u == "" {
			return
		}
		if _, err := url.ParseRequestURI(u); err != nil {
			return
		}
		if !seen[u] {
			seen[u] = true
			urls = append(urls, u)
		}
	}

	// Pass 1: OSC 8 hyperlink targets (the real URL, not the display text)
	for _, m := range osc8Re.FindAllStringSubmatch(input, -1) {
		if len(m) > 1 && m[1] != "" {
			add(m[1])
		}
	}

	// Pass 2: strip all ANSI, then extract plain-text URLs
	clean := ansiRe.ReplaceAllString(input, "")
	for _, m := range urlRe.FindAllString(clean, -1) {
		add(m)
	}

	return urls
}

func balanceParens(u string) string {
	for _, pair := range [][2]byte{{'(', ')'}, {'{', '}'}} {
		open := strings.Count(u, string([]byte{pair[0]}))
		close := strings.Count(u, string([]byte{pair[1]}))
		for close > open && strings.HasSuffix(u, string([]byte{pair[1]})) {
			u = u[:len(u)-1]
			close--
		}
	}
	return u
}

func preview(rawURL string) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid URL: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("  URL:  %s\n", rawURL)
	fmt.Printf("  Host: %s\n", parsed.Host)
	if parsed.Path != "" && parsed.Path != "/" {
		fmt.Printf("  Path: %s\n", parsed.Path)
	}
	if parsed.RawQuery != "" {
		fmt.Printf("  Query: %s\n", parsed.RawQuery)
	}
	if parsed.Fragment != "" {
		fmt.Printf("  Fragment: %s\n", parsed.Fragment)
	}

	client := &http.Client{
		Timeout: 3 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return fmt.Errorf("too many redirects")
			}
			return nil
		},
	}

	req, err := http.NewRequest("GET", rawURL, nil)
	if err != nil {
		return
	}
	req.Header.Set("User-Agent", "tmux-url-picker/0.1")

	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("\n  (fetch failed: %v)\n", err)
		return
	}
	defer resp.Body.Close()

	fmt.Printf("\n  Status: %d %s\n", resp.StatusCode, http.StatusText(resp.StatusCode))

	ct := resp.Header.Get("Content-Type")
	if ct != "" {
		fmt.Printf("  Type:   %s\n", ct)
	}

	if strings.Contains(ct, "text/html") {
		limited := io.LimitReader(resp.Body, 16384)
		body, _ := io.ReadAll(limited)
		if m := titleRe.FindSubmatch(body); len(m) > 1 {
			title := strings.Join(strings.Fields(strings.TrimSpace(string(m[1]))), " ")
			fmt.Printf("  Title:  %s\n", title)
		}
	}
}

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "--preview":
			if len(os.Args) < 3 {
				fmt.Fprintln(os.Stderr, "usage: tmux-url-picker --preview URL")
				os.Exit(1)
			}
			preview(os.Args[2])
			return
		case "--version":
			fmt.Println("tmux-url-picker 0.1.0")
			return
		case "--help":
			fmt.Println("Usage: tmux-url-picker [--preview URL] [--version]")
			fmt.Println("  Reads pane content from stdin and extracts URLs.")
			fmt.Println("  --preview URL  Show info about a URL")
			return
		}
	}

	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading stdin: %v\n", err)
		os.Exit(1)
	}

	for _, u := range extractURLs(string(input)) {
		fmt.Println(u)
	}
}
