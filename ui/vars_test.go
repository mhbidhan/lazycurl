package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
)

const varsTestAccent = "\x1b[38;5;168m"

func withColorProfile(t *testing.T) {
	t.Helper()
	prev := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.ANSI256)
	t.Cleanup(func() { lipgloss.SetColorProfile(prev) })
}

func TestHighlightVarsStylesValidTokens(t *testing.T) {
	withColorProfile(t)

	cases := []struct {
		in   string
		name string
	}{
		{"https://{{host}}/path", "host"},
		{"https://{{ spaced_name }}/path", "spaced_name"},
	}
	for _, tc := range cases {
		got := HighlightVars(tc.in)
		if !strings.Contains(got, varsTestAccent) {
			t.Errorf("HighlightVars(%q) has no accent styling: %q", tc.in, got)
		}
		if stripped := ansi.Strip(got); stripped != tc.in {
			t.Errorf("plain text changed: got %q want %q", stripped, tc.in)
		}
		if !strings.Contains(ansi.Strip(got), tc.name) {
			t.Errorf("highlighted text lost %q: %q", tc.name, got)
		}
	}
}

func TestHighlightVarsLeavesPlainAndMalformedText(t *testing.T) {
	withColorProfile(t)

	for _, in := range []string{
		"https://example.com/a/b?x=1",
		"https://example.com/{{ bad name }}",
		"https://example.com/{{}}",
		"https://example.com/{{unclosed",
	} {
		if got := HighlightVars(in); got != in {
			t.Errorf("HighlightVars(%q) = %q, want unchanged", in, got)
		}
	}
}

func TestHighlightVarsPreservesSurroundingText(t *testing.T) {
	withColorProfile(t)

	in := "https://{{host}}/api/{{version}}"
	got := HighlightVars(in)
	if stripped := ansi.Strip(got); stripped != in {
		t.Fatalf("plain text = %q, want %q", stripped, in)
	}
	if strings.Count(got, varsTestAccent) != 2 {
		t.Fatalf("expected two styled tokens: %q", got)
	}
}

func TestHighlightVarsSurvivesTruncate(t *testing.T) {
	withColorProfile(t)

	in := "https://{{very_long_variable_name}}/path"
	got := ansi.Truncate(HighlightVars(in), 12, "")
	if stripped := ansi.Strip(got); len([]rune(stripped)) > 12 {
		t.Fatalf("truncate width = %d, want <= 12: %q", len([]rune(stripped)), stripped)
	}
}
