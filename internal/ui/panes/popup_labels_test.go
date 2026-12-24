package panes

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestUnfocusedPopupLabelsUseTextColor(t *testing.T) {
	box := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Width(40).Render("")
	faded := injectFooter(injectTitle(box, "", "Description", 40, false), "2 files", false)
	got := InjectFooter(InjectTitle(box, "", "Description", 40, false), "2 files", false)
	if ansi.Strip(got) != ansi.Strip(faded) {
		t.Fatalf("recoloring changed the box:\n%s", ansi.Strip(got))
	}
	for _, label := range []string{"Description", "2 files"} {
		// A reset right before the label means the border color does not reach it.
		if !strings.Contains(got, "\x1b[m"+label) {
			t.Errorf("%q still has the border color: %q", label, got)
		}
	}
}
