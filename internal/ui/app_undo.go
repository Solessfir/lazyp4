package ui

import (
	"context"
	"errors"
	"fmt"
	"time"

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
	shelf string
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

// revertWithUndo snapshots files and then reverts them within the given changelist,
// or wherever they are open when it is empty. Files that cannot be snapshotted are
// still reverted, and the returned note says why that cannot be undone.
func revertWithUndo(client p4.Client, clientFiles []string, clID string, revert func(scope string, files []string) error) (undo *undoEntry, note string, err error) {
	shelf, origins, err := client.ShelveForUndo(clientFiles, clID)
	if err != nil {
		if shelf != "" {
			return nil, "", fmt.Errorf("files are in CL %s: %w", shelf, err)
		}
		return nil, "no undo: " + err.Error(), revert(clID, clientFiles)
	}
	// Includes the other half of moved files, which cannot be reverted alone.
	files := make([]string, 0, len(origins))
	for file := range origins {
		files = append(files, file)
	}
	if err := revert(shelf, files); err != nil {
		return nil, "", errors.Join(err, client.CancelUndo(shelf, origins))
	}
	return &undoEntry{label: "revert of " + pluralFiles(len(clientFiles)), shelf: shelf, origins: origins}, "", nil
}

func (a *App) pushUndo(e undoEntry) {
	a.undo = append(a.undo, e)
	if len(a.undo) > maxUndo {
		dropped := a.undo[0]
		a.undo = a.undo[1:]
		if dropped.shelf != "" {
			client := *a.client
			go func() { _ = client.DiscardUndo(context.Background(), dropped.shelf) }()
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
	return a.guarded("Undoing", func() tea.Msg {
		var err error
		if e.shelf != "" {
			err = client.RestoreUndo(e.shelf, e.origins)
		} else {
			err = client.ReopenToOrigins(e.origins)
		}
		if err == nil && e.createdCL != "" {
			_ = client.DeleteChange(e.createdCL)
		}
		return undoDoneMsg{label: e.label, shelf: e.shelf, err: err}
	})
}

func (a *App) handleUndoDone(m undoDoneMsg) (tea.Model, tea.Cmd) {
	if m.err == nil {
		a.status = "Undid " + m.label
		a.cmdLog.Add("undo "+m.label, "done")
		return a, a.refresh()
	}
	a.status = "undo failed: " + m.err.Error()
	if m.shelf != "" {
		// No longer an undo step, so it shows up in Shelved and is not deleted on exit.
		a.status += " - your changes are in Shelved, CL " + m.shelf
	}
	a.cmdLog.Add("undo "+m.label, "error: "+m.err.Error())
	return a, tea.Batch(a.refresh(), a.cmdLoadShelved())
}

// undoCleanupTimeout bounds how long quitting waits for a server that stopped answering.
const undoCleanupTimeout = 10 * time.Second

// DiscardUndoSnapshots deletes the undo shelves this session created. Call on exit.
func (a *App) DiscardUndoSnapshots() {
	if a.offlineMode {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), undoCleanupTimeout)
	defer cancel()
	for _, e := range a.undo {
		if e.shelf != "" {
			_ = a.client.DiscardUndo(ctx, e.shelf)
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
