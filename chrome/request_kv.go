package chrome

import (
	"fmt"
	"strings"

	"github.com/mhbidhan/lazycurl/store"
)

// renderKVRows draws one structured key/value table. Selection is drawn here
// so the viewport content and the cursor cannot disagree about which row is
// active.
func renderKVRows(rows []store.KeyValueField, selected int) string {
	if len(rows) == 0 {
		return "(no rows)"
	}
	var b strings.Builder
	for i, row := range rows {
		marker := "[ ]"
		if row.Enabled {
			marker = "[x]"
		}
		prefix := "  "
		if i == selected {
			prefix = "> "
		}
		fmt.Fprintf(&b, "%s%s %s  %s", prefix, marker, row.Key, row.Value)
		if row.Type != "" && row.Type != "text" {
			b.WriteString("  (" + row.Type + ")")
		}
		b.WriteString("\n")
	}
	return strings.TrimRight(b.String(), "\n")
}
