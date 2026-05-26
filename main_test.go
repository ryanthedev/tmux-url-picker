package main

import (
	"strings"
	"testing"
)

func assertURLs(t *testing.T, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Errorf("got %d URLs %v, want %d %v", len(got), got, len(want), want)
		return
	}
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestPlainURLs(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{"simple https", "check out https://example.com for more", []string{"https://example.com"}},
		{"with path and query", "visit https://example.com/page?q=test&lang=en#section", []string{"https://example.com/page?q=test&lang=en#section"}},
		{"multiple", "https://foo.com and https://bar.com", []string{"https://foo.com", "https://bar.com"}},
		{"trailing period", "Visit https://example.com.", []string{"https://example.com"}},
		{"trailing comma", "https://example.com, more", []string{"https://example.com"}},
		{"in parens", "(https://example.com/path)", []string{"https://example.com/path"}},
		{"balanced parens in path", "https://en.wikipedia.org/wiki/Foo_(bar) ok", []string{"https://en.wikipedia.org/wiki/Foo_(bar)"}},
		{"markdown link", "[click](https://example.com/page)", []string{"https://example.com/page"}},
		{"angle brackets", "<https://example.com/path>", []string{"https://example.com/path"}},
		{"dedup", "https://example.com and https://example.com", []string{"https://example.com"}},
		{"http", "http://example.com/old", []string{"http://example.com/old"}},
		{"no URLs", "just some text", nil},
		{"localhost with port", "http://localhost:3000/api/v1", []string{"http://localhost:3000/api/v1"}},
		{"IP with port", "http://192.168.1.1:8080/path", []string{"http://192.168.1.1:8080/path"}},
		{"complex query", "https://example.com/search?q=hello+world&page=2&sort=desc", []string{"https://example.com/search?q=hello+world&page=2&sort=desc"}},
		{"github PR URL", "https://github.com/anthropics/claude-code/pull/12345", []string{"https://github.com/anthropics/claude-code/pull/12345"}},
		{"trailing semicolon", "https://example.com;", []string{"https://example.com"}},
		{"trailing exclamation", "Check https://example.com!", []string{"https://example.com"}},
		{"double parens in path", "https://example.com/wiki/A_(B_(C))", []string{"https://example.com/wiki/A_(B_(C))"}},
		{"literal backslash-escape in scrollback", `https://github.com/user/repo/pull/123\x1b[0m`, []string{"https://github.com/user/repo/pull/123"}},
		{"literal BEL in scrollback", `https://docs.example.com/hidden-url\x07visible`, []string{"https://docs.example.com/hidden-url"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertURLs(t, extractURLs(tt.input), tt.want)
		})
	}
}

func TestOSC8URLs(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{
			"BEL terminator",
			"\x1b]8;;https://example.com\x07click here\x1b]8;;\x07",
			[]string{"https://example.com"},
		},
		{
			"ST terminator",
			"\x1b]8;;https://example.com\x1b\\click here\x1b]8;;\x1b\\",
			[]string{"https://example.com"},
		},
		{
			"with params",
			"\x1b]8;id=link1;https://example.com/path\x07text\x1b]8;;\x07",
			[]string{"https://example.com/path"},
		},
		{
			"multiple links",
			"\x1b]8;;https://foo.com\x07foo\x1b]8;;\x07 \x1b]8;;https://bar.com\x07bar\x1b]8;;\x07",
			[]string{"https://foo.com", "https://bar.com"},
		},
		{
			"display text differs from URL",
			"\x1b]8;;https://example.com/actual\x07PR #123\x1b]8;;\x07",
			[]string{"https://example.com/actual"},
		},
		{
			"dedup with plain text",
			"\x1b]8;;https://example.com\x07https://example.com\x1b]8;;\x07",
			[]string{"https://example.com"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertURLs(t, extractURLs(tt.input), tt.want)
		})
	}
}

func TestURLsWithANSI(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{
			"URL with color codes",
			"\x1b[32mhttps://example.com\x1b[0m",
			[]string{"https://example.com"},
		},
		{
			"URL split by color codes mid-URL",
			"\x1b[1mhttps://\x1b[34mexample.com\x1b[0m/path",
			[]string{"https://example.com/path"},
		},
		{
			"URL in colored error message",
			"\x1b[31mError:\x1b[0m see https://docs.example.com/errors",
			[]string{"https://docs.example.com/errors"},
		},
		{
			"bold + underline around URL",
			"\x1b[1m\x1b[4mhttps://example.com/important\x1b[0m",
			[]string{"https://example.com/important"},
		},
		{
			"256-color codes",
			"\x1b[38;5;82mhttps://example.com\x1b[0m",
			[]string{"https://example.com"},
		},
		{
			"cursor movement before URL",
			"\x1b[5;10Hhttps://example.com/positioned",
			[]string{"https://example.com/positioned"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertURLs(t, extractURLs(tt.input), tt.want)
		})
	}
}

func TestBalanceParens(t *testing.T) {
	tests := []struct {
		input, want string
	}{
		{"https://example.com", "https://example.com"},
		{"https://example.com)", "https://example.com"},
		{"https://example.com/wiki/Foo_(bar)", "https://example.com/wiki/Foo_(bar)"},
		{"https://example.com/wiki/Foo_(bar))", "https://example.com/wiki/Foo_(bar)"},
		{"https://example.com}", "https://example.com"},
		{"https://example.com/a(b)c", "https://example.com/a(b)c"},
	}

	for _, tt := range tests {
		got := balanceParens(tt.input)
		if got != tt.want {
			t.Errorf("balanceParens(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestPreservesOrder(t *testing.T) {
	input := "first https://a.com then https://b.com then https://c.com"
	assertURLs(t, extractURLs(input), []string{"https://a.com", "https://b.com", "https://c.com"})
}

func TestOSC8PrioritizedOverPlainText(t *testing.T) {
	// OSC 8 target URL should appear, display text URL should be deduped
	input := "\x1b]8;;https://real-url.com\x07https://display-url.com\x1b]8;;\x07"
	got := extractURLs(input)
	if len(got) != 2 {
		t.Fatalf("expected 2 URLs, got %v", got)
	}
	if got[0] != "https://real-url.com" {
		t.Errorf("first URL should be OSC 8 target, got %q", got[0])
	}
}

func TestLargeInput(t *testing.T) {
	var b strings.Builder
	for i := 0; i < 1000; i++ {
		b.WriteString("line without urls\n")
	}
	b.WriteString("found: https://example.com/target\n")
	for i := 0; i < 1000; i++ {
		b.WriteString("more text\n")
	}
	got := extractURLs(b.String())
	assertURLs(t, got, []string{"https://example.com/target"})
}

func TestClaudeCodeLikeOutput(t *testing.T) {
	// Simulates output you'd see from Claude Code in tmux:
	// colored text, OSC 8 links, cursor positioning
	input := strings.Join([]string{
		"\x1b[1m\x1b[36m⏺ \x1b[0mI found the issue in \x1b]8;;https://github.com/user/repo/blob/main/src/index.ts#L42\x07src/index.ts:42\x1b]8;;\x07",
		"",
		"\x1b[32m  Here's the fix:\x1b[0m",
		"",
		"  See \x1b[4mhttps://docs.example.com/api/v2/errors#timeout\x1b[0m for details.",
		"",
		"\x1b[33m  Related: https://github.com/user/repo/issues/123\x1b[0m",
	}, "\n")

	got := extractURLs(input)
	want := []string{
		"https://github.com/user/repo/blob/main/src/index.ts#L42",
		"https://docs.example.com/api/v2/errors#timeout",
		"https://github.com/user/repo/issues/123",
	}
	assertURLs(t, got, want)
}
