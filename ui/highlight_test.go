package ui

import (
	"strings"
	"testing"
)

func TestHighlight(t *testing.T) {
	if got := Highlight(`{"a":1}`, "application/json"); !strings.Contains(got, "a") {
		t.Fatalf("got %q", got)
	}
	if got := Highlight("<a/>", "text/xml"); !strings.Contains(got, "a") {
		t.Fatalf("got %q", got)
	}
	if got := Highlight("plain", "text/plain"); !strings.Contains(got, "plain") {
		t.Fatalf("got %q", got)
	}
}
