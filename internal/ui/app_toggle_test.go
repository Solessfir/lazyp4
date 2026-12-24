package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/solessfir/lazyp4/internal/p4"
)

func toggleTestApp(t *testing.T, file p4.OpenedFile) *App {
	t.Helper()
	root := t.TempDir()
	a := New(&p4.Client{Workspace: "ws", Root: root}, 0, "", false)
	a.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	a.browserPane.SetRoots("//d", filepath.ToSlash(root))
	local := filepath.ToSlash(filepath.Join(root, "a.txt"))
	a.browserPane.LoadChildrenFast(filepath.ToSlash(root), nil, []p4.WorkspaceEntry{{ClientPath: local, DepotPath: "//d/a.txt"}})
	a.browserPane.NavigateTo(local)
	if sel := a.browserPane.SelectedEntry(); sel == nil || sel.IsDir {
		t.Fatal("fixture did not select the file")
	}
	file.DepotFile, file.ClientFile = "//d/a.txt", "//ws/a.txt"
	a.fileList.SetChangelists([]p4.Changelist{{ID: "default", Files: []p4.OpenedFile{file}}})
	return a
}

func TestToggleRefusesFilesWhoseRecordWouldBeLost(t *testing.T) {
	for name, f := range map[string]p4.OpenedFile{
		"move":       {Action: p4.ActionMove},
		"integrate":  {Action: p4.ActionInteg},
		"branch":     {Action: p4.ActionBranch},
		"unresolved": {Action: p4.ActionEdit, NeedsResolve: true},
		"recreated":  {Action: p4.ActionDelete},
	} {
		a := toggleTestApp(t, f)
		if name == "recreated" {
			if err := os.WriteFile(filepath.Join(a.client.Root, "a.txt"), []byte("new"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		if a.cmdToggleFile() != nil || !strings.Contains(a.status, "use d") {
			t.Errorf("%s: toggled instead of refusing: %q", name, a.status)
		}
	}
}

func TestToggleAsksBeforeClosingChangedFile(t *testing.T) {
	fakeP4(t)
	a := toggleTestApp(t, p4.OpenedFile{Action: p4.ActionEdit})
	changed := toggleDoneMsg{id: a.opID, infoRequest: a.infoRequest, clientFile: "//ws/a.txt", name: "a.txt", changed: true}
	a.Update(changed)
	if a.confirm == nil || a.confirm.kind != confirmKindClose {
		t.Fatal("changed file did not ask")
	}
	if _, cmd := a.Update(tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}); a.confirm == nil || unwrapActivityResult(cmd) != nil {
		t.Fatal("second space answered the question")
	}
	a.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if a.confirm != nil {
		t.Fatal("esc did not cancel")
	}

	a.showHelp = true
	a.Update(changed)
	if a.confirm != nil {
		t.Fatal("late answer opened a prompt over another window")
	}
}

func TestToggleIgnoresRepeatWhileRunning(t *testing.T) {
	a := toggleTestApp(t, p4.OpenedFile{Action: p4.ActionEdit})
	if a.cmdToggleFile() == nil || a.cmdToggleFile() != nil {
		t.Fatal("a repeated press started a second toggle")
	}
}
