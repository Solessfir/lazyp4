package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/solessfir/lazyp4/internal/p4"
)

func TestSubmitModalSaysWhatWillBeSubmitted(t *testing.T) {
	changed := p4.OpenedFile{DepotFile: "//d/a", Action: p4.ActionEdit, HasChanges: true}
	unchanged := p4.OpenedFile{DepotFile: "//d/b", Action: p4.ActionEdit}
	a := New(&p4.Client{}, 0, "", false)
	a.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	a.fileList.SetChangelists([]p4.Changelist{{ID: "41", Files: []p4.OpenedFile{changed, unchanged, changed}}})
	for _, test := range []struct {
		files  []p4.OpenedFile
		want   []string
		absent string
	}{
		{nil, []string{"CL 41, all 3 files", "1 file has no changes and will be closed"}, "marked"},
		{[]p4.OpenedFile{changed}, []string{"1 marked file"}, "will be closed"},
		{[]p4.OpenedFile{unchanged, unchanged}, []string{"2 marked files", "2 files have no changes and will be closed"}, "all"},
	} {
		a.modal = newSubmitModal("41", test.files)
		view := ansi.Strip(a.renderModal())
		for _, want := range test.want {
			if !strings.Contains(view, want) {
				t.Errorf("submit window lacks %q:\n%s", want, view)
			}
		}
		if strings.Contains(view, test.absent) {
			t.Errorf("submit window wrongly says %q:\n%s", test.absent, view)
		}
	}
}
