package ui

import "testing"

func TestCopyToClipboardNoTool(t *testing.T) {
	// Best-effort; just ensure it returns without panic.
	_ = CopyToClipboard("x")
}
