package ui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"

	"github.com/solessfir/lazyp4/internal/p4"
)

// maxUndo bounds how many undo snapshots (each a shelf for reverts) are kept.
const maxUndo = 10

// undoEntry reverses one revert or move. Reverts keep their content in shelf.
type undoEntry struct {
	label     string
	shelf     string
	origins   map[string]p4.OriginCL
	createdCL string // changelist the undone action created, deleted once empty again
}

type undoDoneMsg struct {
	label string
	err   error
}

// originsFor records which changelist each client file is opened in right now.
func (a *App) originsFor(clientFiles []string) map[string]p4.OriginCL {
	want := make(map[string]bool, len(clientFiles))
	for _, f := range clientFiles {
		want[f] = true
	}
	origins := make(map[string]p4.OriginCL, len(clientFiles))
	for _, cl := range a.fileList.Changelists() {
		for _, f := range cl.Files {
			if want[f.ClientFile] {
				origins[f.ClientFile] = p4.OriginCL{ID: cl.ID, Description: cl.Description}
			}
		}
	}
	return origins
}

// snapshotForUndo shelves files into an undo changelist and returns it, or ""
// when snapshotting failed and the files were put back where they were.
func snapshotForUndo(client p4.Client, clientFiles []string, origins map[string]p4.OriginCL) string {
	// Without every file's origin, undo could not put them back where they were.
	if len(clientFiles) == 0 || len(origins) != len(clientFiles) {
		return ""
	}
	shelf, err := client.ShelveForUndo(clientFiles)
	if err == nil {
		return shelf
	}
	if shelf != "" {
		_ = client.ReopenToOrigins(origins)
		_ = client.DeleteChange(shelf)
	}
	return ""
}

func (a *App) pushUndo(e undoEntry) {
	a.undo = append(a.undo, e)
	if len(a.undo) > maxUndo {
		dropped := a.undo[0]
		a.undo = a.undo[1:]
		if dropped.shelf != "" {
			client := *a.client
			go func() { _ = client.DiscardUndo(dropped.shelf) }()
		}
	}
}

func (a *App) cmdUndo() tea.Cmd {
	if a.opRunning {
		a.status = a.opName + " in progress"
		return nil
	}
	if len(a.undo) == 0 {
		a.status = "Nothing to undo"
		return nil
	}
	e := a.undo[len(a.undo)-1]
	a.undo = a.undo[:len(a.undo)-1]
	client := *a.client
	return a.withActivity("Undoing", func() tea.Msg {
		var err error
		if e.shelf != "" {
			err = client.RestoreUndo(e.shelf, e.origins)
		} else {
			err = client.ReopenToOrigins(e.origins)
		}
		if err == nil && e.createdCL != "" {
			_ = client.DeleteChange(e.createdCL)
		}
		return undoDoneMsg{label: e.label, err: err}
	})
}

func (a *App) handleUndoDone(m undoDoneMsg) (tea.Model, tea.Cmd) {
	if m.err != nil {
		a.status = "undo failed: " + m.err.Error()
		a.cmdLog.Add("undo "+m.label, "error: "+m.err.Error())
	} else {
		a.status = "Undid " + m.label
		a.cmdLog.Add("undo "+m.label, "done")
	}
	return a, a.refresh()
}

// DiscardUndoSnapshots deletes the undo shelves this session created. Call on exit.
func (a *App) DiscardUndoSnapshots() {
	for _, e := range a.undo {
		if e.shelf != "" {
			_ = a.client.DiscardUndo(e.shelf)
		}
	}
	a.undo = nil
}

func pluralFiles(n int) string { return plural(n, "file") }

// plural formats a count with its noun, e.g. "1 file", "3 files".
func plural(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", n, noun)
}

func revertUndo(shelf string, origins map[string]p4.OriginCL, n int) *undoEntry {
	if shelf == "" {
		return nil
	}
	return &undoEntry{label: "revert of " + pluralFiles(n), shelf: shelf, origins: origins}
}

// withoutUndoShelves hides this session's undo snapshots. Snapshots left by an
// earlier session that exited abnormally stay visible so they can be recovered.
func (a *App) withoutUndoShelves(cls []p4.ShelvedCL) []p4.ShelvedCL {
	if len(a.undo) == 0 {
		return cls
	}
	hidden := make(map[string]bool, len(a.undo))
	for _, e := range a.undo {
		hidden[e.shelf] = true
	}
	out := cls[:0:0]
	for _, cl := range cls {
		if !hidden[cl.ID] {
			out = append(out, cl)
		}
	}
	return out
}
