package panes

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/solessfir/lazyp4/internal/p4"
)

func TestLongPendingRowsStayOnOneLine(t *testing.T) {
	p := NewFileListPane()
	p.SetSize(30, 8)
	p.SetChangelists([]p4.Changelist{{
		ID:          "41",
		Description: "A description much longer than the pane is wide\nand a second line",
		Files:       []p4.OpenedFile{{DepotFile: "//depot/main/AnExtremelyLongFileNameThatCannotFit.uasset", Action: p4.ActionEdit}},
	}})
	view := ansi.Strip(p.View())
	if lipgloss.Height(view) != 8 || lipgloss.Width(view) != 30 || !strings.Contains(view, "╰") {
		t.Fatalf("long rows broke the pane box:\n%s", view)
	}
	if !strings.Contains(view, "(1 file)") {
		t.Fatalf("long description hid the file count:\n%s", view)
	}
}
