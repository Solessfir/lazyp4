package panes

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/solessfir/lazyp4/internal/p4"
)

func TestDepotBrowserShowsActionLetters(t *testing.T) {
	p := NewBrowserPane()
	p.SetSize(60, 10)
	p.SetRoots("//depot/main", "//ws")
	p.ToggleMode()
	root := p.RootPath()
	mine, theirs := root+"/mine.txt", root+"/theirs.txt"
	p.SetOpenedLetters(map[string]string{mine: "M"})
	p.LoadChildren(root, nil, []string{mine, theirs}, nil, map[string]bool{mine: true}, map[string]bool{theirs: true})
	view := ansi.Strip(p.View())
	if !strings.Contains(view, "M mine.txt") || !strings.Contains(view, "● theirs.txt") {
		t.Fatalf("depot tree shows the wrong open markers:\n%s", view)
	}
}

func TestSearchResultsKnowTheirDepotAndLocalPaths(t *testing.T) {
	p := NewBrowserPane()
	p.SetSize(24, 10)
	p.SetRoots("//depot/main", "//ws")
	p.LoadSearchIndex([]p4.WorkspaceEntry{{ClientPath: "//ws/dir/file.txt", DepotPath: "//depot/main/dir/file.txt", LocalPath: "/ws/dir/file.txt"}})
	p.filter = "file"
	sel := p.SelectedEntry()
	if sel == nil || sel.DepotPath != "//depot/main/dir/file.txt" || sel.LocalPath != "/ws/dir/file.txt" {
		t.Fatalf("search result selection = %+v", sel)
	}
	p.filter = strings.Repeat("long filter ", 9)
	if got := lipgloss.Height(p.View()); got != 10 {
		t.Fatalf("long filter made the pane %d rows", got)
	}
}
