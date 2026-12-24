package ui

import (
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/solessfir/lazyp4/internal/p4"
)

func keyTestApp() *App {
	a := New(&p4.Client{Workspace: "ws", Root: "/ws"}, 0, "", false)
	a.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	a.active = paneFileList
	a.fileList.SetChangelists([]p4.Changelist{
		{ID: "default", Files: []p4.OpenedFile{{DepotFile: "//d/m/a", ClientFile: "//ws/a"}, {DepotFile: "//d/m/b", ClientFile: "//ws/b"}}},
		{ID: "7", Files: []p4.OpenedFile{{DepotFile: "//d/m/c", ClientFile: "//ws/c"}}},
	})
	a.fileList.SetCursor(1)
	return a
}

func press(a *App, key rune) { a.Update(tea.KeyPressMsg{Code: key, Text: string(key)}) }

func TestLazygitSubmitAndShelveKeys(t *testing.T) {
	a := keyTestApp()
	press(a, 'c')
	if a.modal == nil {
		t.Fatal("c did not open submit")
	}
	for key, noRevert := range map[rune]bool{'s': false, 'S': true} {
		a = keyTestApp()
		press(a, key)
		if a.modal != nil || a.shelveModal == nil || a.shelveModal.noRevert != noRevert {
			t.Fatalf("%c did not open the matching shelve form", key)
		}
	}
}

func TestSubmitKeyDoesNotCancelRunningOperation(t *testing.T) {
	a := keyTestApp()
	cancelled := false
	a.opRunning, a.opName, a.opCancel = true, "Syncing", func() { cancelled = true }
	press(a, 'c')
	if cancelled || a.modal != nil {
		t.Fatal("c acted on a running operation")
	}
	press(a, 'X')
	if !cancelled {
		t.Fatal("X did not cancel")
	}
}

func TestMarkAllStaysInChangelist(t *testing.T) {
	a := keyTestApp()
	press(a, 'a')
	if got := len(a.fileList.MarkedFiles()); got != 2 {
		t.Fatalf("marked %d files, want the 2 in the selected changelist", got)
	}
	press(a, 'a')
	if len(a.fileList.MarkedFiles()) != 0 {
		t.Fatal("second a did not unmark")
	}
}

func TestEditorCommandKeepsArguments(t *testing.T) {
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "code --wait")
	got, err := editorCommand()
	if err != nil || len(got) != 2 || got[0] != "code" || got[1] != "--wait" {
		t.Fatalf("editorCommand() = %q, %v", got, err)
	}
}
