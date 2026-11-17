package tui

import (
	"os"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestDumpViews(t *testing.T) {
	out := os.Getenv("HS_DUMP")
	if out == "" {
		t.Skip()
	}
	m := sandbox(t)
	send(m, tea.WindowSizeMsg{Width: 150, Height: 34})
	var b strings.Builder
	for _, k := range []string{"1", "2", "3", "4", "5", "6", "7", "8", "9"} {
		keys(m, k)
		if k == "3" {
			keys(m, "j", "j", "j", "j")
		}
		b.WriteString(stripANSI(m.View()) + "\n\n=====\n\n")
	}
	keys(m, "3", "a")
	b.WriteString(stripANSI(m.View()) + "\n\n=====\n\n")
	keys(m, "esc", ":")
	b.WriteString(stripANSI(m.View()) + "\n")
	os.WriteFile(out, []byte(b.String()), 0o644)
}
