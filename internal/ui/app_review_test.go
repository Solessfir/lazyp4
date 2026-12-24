package ui

import (
	"reflect"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/solessfir/lazyp4/internal/p4"
)

func pendingApp() *App {
	a := New(&p4.Client{Workspace: "ws", Root: "/ws"}, 0, "", true)
	a.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	file := func(path string) p4.OpenedFile {
		return p4.OpenedFile{DepotFile: "//d/main/" + path, ClientFile: "//ws/" + path, Action: p4.ActionEdit, Change: "default", HasChanges: true}
	}
	a.fileList.SetChangelists([]p4.Changelist{{ID: "default", Files: []p4.OpenedFile{file("a/b/one.go"), file("a/b/two.go"), file("c/three.go")}}})
	a.active = paneFileList
	a.updateFocus()
	return a
}

func TestFolderRowActsOnlyOnItsFiles(t *testing.T) {
	a := pendingApp()
	a.fileList.SetCursor(1) // a/b
	want := []string{"//ws/a/b/one.go", "//ws/a/b/two.go"}
	names := func(files []p4.OpenedFile) (out []string) {
		for _, f := range files {
			out = append(out, f.ClientFile)
		}
		return out
	}
	if got := names(a.filesToShelve()); !reflect.DeepEqual(got, want) {
		t.Errorf("shelve acts on %v", got)
	}
	if got := names(a.filesToMove()); !reflect.DeepEqual(got, want) {
		t.Errorf("move acts on %v", got)
	}
	a.Update(tea.KeyPressMsg{Code: 'd', Text: "d"})
	if a.confirm == nil || !reflect.DeepEqual(a.confirm.files, want) {
		t.Errorf("discard acts on %+v", a.confirm)
	}
	a.confirm = nil
	a.fileList.SetCursor(0)
	if got := a.filesToShelve(); len(got) != 3 {
		t.Errorf("changelist row stands for %d files", len(got))
	}
}

func TestGuardedChangeBlocksOthersAndDelaysQuit(t *testing.T) {
	a := pendingApp()
	done := a.guarded("Reverting", func() tea.Msg { return statusMsg{text: "reverted"} })
	if done == nil || a.guarded("Undoing", func() tea.Msg { return nil }) != nil {
		t.Fatal("two changes ran at once")
	}
	a.undo = []undoEntry{{label: "x"}}
	for _, key := range "zced" {
		a.Update(tea.KeyPressMsg{Code: key, Text: string(key)})
	}
	if len(a.undo) != 1 || a.modal != nil || a.confirm != nil {
		t.Fatal("a key started another change during a revert")
	}
	if cmd := a.quit(); cmd != nil || !a.quitting {
		t.Fatal("quit interrupted a revert")
	}
	_, cmd := a.Update(done())
	if a.opRunning || a.status != "reverted" || cmd == nil {
		t.Fatal("finished change did not release the app")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("app did not quit after the revert finished")
	}
}

func TestFailedUndoPointsToItsShelf(t *testing.T) {
	a := pendingApp()
	a.Update(undoDoneMsg{label: "revert", shelf: "41", err: errFixture{}})
	if !strings.Contains(a.status, "CL 41") {
		t.Fatalf("status does not say where the work is: %q", a.status)
	}
	if got := a.withoutUndoShelves([]p4.ShelvedCL{{ID: "41"}}); len(got) != 1 {
		t.Fatal("shelf of a failed undo is hidden")
	}
}

type errFixture struct{}

func (errFixture) Error() string { return "refused" }

func TestHelpCursorReachesEveryBinding(t *testing.T) {
	for _, height := range []int{60, 40, 12} {
		a := openSearchableHelp(t, 120, height)
		_, total := a.helpPosition()
		for i := 1; i < total; i++ {
			a.Update(tea.KeyPressMsg{Code: tea.KeyDown})
			position, _ := a.helpPosition()
			line, top := a.helpBindingLines()[a.helpCursor], a.helpViewport.YOffset()
			if position != i+1 || line < top || line >= top+a.helpViewport.Height() {
				t.Fatalf("height %d: binding %d is unreachable or off screen", height, i+1)
			}
		}
	}
}

func TestHelpIgnoresClicksAndFollowsPastedFilter(t *testing.T) {
	a := openSearchableHelp(t, 120, 40)
	a.Update(tea.MouseClickMsg{X: 1, Y: 5, Button: tea.MouseLeft})
	if a.active != paneLog {
		t.Fatal("click went through help")
	}
	a.Update(tea.KeyPressMsg{Code: tea.KeyEnd})
	a.Update(tea.PasteMsg{Content: "focus"})
	if position, _ := a.helpPosition(); position != 1 {
		t.Fatalf("pasted filter left the cursor at %d", position)
	}
}

func TestSmallTerminalsKeepLayoutAndClicksInBounds(t *testing.T) {
	for _, right := range []bool{false, true} {
		for width := 1; width <= 100; width += 33 {
			for height := 2; height <= 26; height += 3 {
				a := pendingApp()
				a.SetPendingRight(right)
				a.Update(tea.WindowSizeMsg{Width: width, Height: height})
				if got := lipgloss.Height(a.View().Content); got > height {
					t.Fatalf("right=%v %dx%d: view is %d rows", right, width, height, got)
				}
				if g := a.geometry(); g.main.h < 0 {
					t.Fatalf("right=%v %dx%d: main view height %d", right, width, height, g.main.h)
				}
				if p := a.paneAt(0, height-1); p != -1 {
					t.Fatalf("right=%v %dx%d: hotkey bar belongs to pane %v", right, width, height, p)
				}
			}
		}
	}
}

func TestHiddenLogLosesFocusAndFullScreenLogFills(t *testing.T) {
	a := pendingApp()
	a.active = paneCmdLog
	a.screenMode = screenFull
	if got := lipgloss.Height(a.renderBody()); got != 39 {
		t.Fatalf("full screen log is %d rows", got)
	}
	a.Update(tea.KeyPressMsg{Code: '@', Text: "@"})
	if a.active == paneCmdLog {
		t.Fatal("hidden log kept focus")
	}
}

func TestStreamSwitchPromptShowsItsKeys(t *testing.T) {
	a := pendingApp()
	a.streamSwitch = &streamSwitchModal{stream: "//d/dev", opened: 1}
	if hint := ansi.Strip(a.renderHotkeys()); !strings.Contains(hint, "Carry over: r") {
		t.Fatalf("prompt hides its keys: %q", hint)
	}
}

func TestSplitCommandKeepsQuotedPaths(t *testing.T) {
	for line, want := range map[string][]string{
		`code --wait`: {"code", "--wait"},
		`"C:\Program Files\Microsoft VS Code\Code.exe" --wait`: {`C:\Program Files\Microsoft VS Code\Code.exe`, "--wait"},
		`emacs -nw --eval '(a b)'`:                             {"emacs", "-nw", "--eval", "(a b)"},
	} {
		if got := splitCommand(line); !reflect.DeepEqual(got, want) {
			t.Errorf("splitCommand(%q) = %q", line, got)
		}
	}
}
