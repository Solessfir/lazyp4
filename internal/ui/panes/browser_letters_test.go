package panes

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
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
