package p4

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// UndoDescription marks the changelists lazyp4 creates to hold undo snapshots.
const UndoDescription = "lazyp4 undo"

// OriginCL is where a file was opened before an undoable action.
type OriginCL struct {
	ID          string // "default" or a changelist number
	Description string // used to recreate the changelist if it was deleted meanwhile
}

// ShelveForUndo moves files into a new changelist and shelves them, so a later
// revert of that changelist can be undone with RestoreUndo. It returns that
// changelist and where every file in it came from. A non-empty scope rejects files
// that are no longer open in that changelist. On error the files are back where they
// were, unless a changelist is returned too: then some are still open in it.
func (c *Client) ShelveForUndo(clientFiles []string, scope string) (string, map[string]OriginCL, error) {
	if len(clientFiles) == 0 {
		return "", nil, errors.New("select files to snapshot")
	}
	before, err := c.openedChanges("")
	if err != nil {
		return "", nil, err
	}
	for _, file := range clientFiles {
		change := before[file]
		if change == "" {
			return "", nil, fmt.Errorf("%s is not open", file)
		}
		if scope != "" && change != scope {
			return "", nil, fmt.Errorf("%s moved to CL %s", file, change)
		}
	}
	descriptions, err := c.PendingDescriptions()
	if err != nil {
		return "", nil, err
	}
	clID, err := c.CreateChange(UndoDescription)
	if err != nil {
		return "", nil, err
	}

	everyOrigin := make(map[string]OriginCL, len(before))
	for file, change := range before {
		everyOrigin[file] = OriginCL{ID: change, Description: descriptions[change]}
	}
	origins := make(map[string]OriginCL, len(clientFiles))
	for _, file := range clientFiles {
		origins[file] = everyOrigin[file]
	}
	err = func() error {
		if _, err := c.ReopenFiles(clID, clientFiles); err != nil {
			return err
		}
		// Reopening one half of a move brings its other half along.
		moved, err := c.openedChanges(clID)
		if err != nil {
			return err
		}
		for file := range moved {
			origins[file] = everyOrigin[file]
		}
		if len(moved) != len(origins) {
			return fmt.Errorf("only %d of %d files could be moved to the snapshot", len(moved), len(origins))
		}
		if _, err := c.run("shelve", "-c", clID); err != nil {
			return err
		}
		shelved, err := c.shelvedFiles(clID)
		if err != nil {
			return err
		}
		if len(shelved) != len(origins) {
			return fmt.Errorf("only %d of %d files could be shelved", len(shelved), len(origins))
		}
		return nil
	}()
	if err != nil {
		if _, stranded := c.reopenStranded(clID, everyOrigin); stranded != nil {
			return clID, nil, errors.Join(err, stranded)
		}
		// Nothing was reverted, so a partial shelf holds nothing unique.
		_ = c.DeleteShelf(clID)
		_ = c.DeleteChange(clID)
		return "", nil, err
	}
	return clID, origins, nil
}

// CancelUndo puts snapshotted files that were not reverted back in their
// changelists. If some were reverted, the shelf is the only copy of their
// content, so it is kept and the error names it.
func (c *Client) CancelUndo(undoCL string, origins map[string]OriginCL) error {
	open, err := c.reopenStranded(undoCL, origins)
	if err != nil {
		return err
	}
	if open < len(origins) {
		return fmt.Errorf("%d of %d files were reverted, their content is in shelved CL %s", len(origins)-open, len(origins), undoCL)
	}
	return c.DiscardUndo(context.Background(), undoCL)
}

// reopenStranded moves files still open in an undo changelist back to their
// origins, and returns how many there were.
func (c *Client) reopenStranded(undoCL string, origins map[string]OriginCL) (int, error) {
	open, err := c.openedChanges(undoCL)
	if err != nil {
		return 0, err
	}
	stranded := make(map[string]OriginCL, len(open))
	for file := range open {
		origin, ok := origins[file]
		if !ok {
			return 0, fmt.Errorf("%s was not part of the snapshot", clientBase(file))
		}
		stranded[file] = origin
	}
	return len(open), c.ReopenToOrigins(stranded)
}

// RestoreUndo unshelves an undo snapshot and reopens each file in its original
// changelist, recreating changelists that no longer exist, then drops the snapshot.
// Unless every file came back, the shelf is kept.
func (c *Client) RestoreUndo(undoCL string, origins map[string]OriginCL) error {
	if err := c.checkUndoTargets(undoCL, origins); err != nil {
		return err
	}
	// -f: a reverted add leaves its local file behind, which unshelve would refuse to replace.
	out, err := c.runZtag("unshelve", "-f", "-s", undoCL, "-c", undoCL)
	if err != nil {
		return fmt.Errorf("unshelve: %w", err)
	}
	restored, err := c.openedChanges(undoCL)
	if err != nil {
		return err
	}
	// p4 exits successfully even when it skips files, such as ones locked by someone else.
	if len(restored) != len(origins) {
		if len(restored) > 0 {
			if _, err := c.run("revert", "-c", undoCL, "//..."); err != nil {
				return err
			}
		}
		message := ztagMessage(out)
		if message == "" {
			message = fmt.Sprintf("only %d of %d files could be restored", len(restored), len(origins))
		}
		return errors.New(message)
	}
	if err := c.ReopenToOrigins(origins); err != nil {
		return err
	}
	// Everything is restored, so a leftover shelf is only clutter.
	_ = c.DiscardUndo(context.Background(), undoCL)
	return nil
}

// checkUndoTargets refuses to restore over files that are open again or that
// were changed on disk since the snapshot, because unshelving would replace them.
func (c *Client) checkUndoTargets(undoCL string, origins map[string]OriginCL) error {
	open, err := c.openedChanges("")
	if err != nil {
		return err
	}
	files := make([]string, 0, len(origins))
	for file := range origins {
		if open[file] != "" {
			return fmt.Errorf("%s is open again", clientBase(file))
		}
		files = append(files, file)
	}
	out, err := c.whereFiles(files)
	if err != nil {
		return fmt.Errorf("files are not in the current workspace view: %w", err)
	}
	mapped := make(map[string]map[string]string, len(files))
	for _, r := range parseZtag(out) {
		if _, excluded := r["unmap"]; excluded {
			delete(mapped, r["clientFile"])
		} else if r["path"] != "" {
			mapped[r["clientFile"]] = r
		}
	}
	for _, file := range files {
		r := mapped[file]
		if r == nil {
			return fmt.Errorf("%s is not in the current workspace view", clientBase(file))
		}
		safe, err := c.replaceable(r["path"], r["depotFile"], undoCL)
		if err != nil {
			return err
		}
		if !safe {
			return fmt.Errorf("%s changed on disk since", clientBase(file))
		}
	}
	return nil
}

// replaceable reports whether a local file holds nothing that would be lost by
// restoring depotFile from the given shelf over it.
func (c *Client) replaceable(localPath, depotFile, shelf string) (bool, error) {
	info, err := os.Lstat(localPath)
	if os.IsNotExist(err) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	if !info.Mode().IsRegular() {
		return false, nil
	}
	if info.Mode().Perm()&0o200 == 0 {
		return true, nil // read-only: synced and never edited
	}
	dir, err := os.MkdirTemp("", "lazyp4-undo-")
	if err != nil {
		return false, err
	}
	defer os.RemoveAll(dir)
	local, err := os.ReadFile(localPath)
	if err != nil {
		return false, err
	}
	// The have revision covers workspaces that keep every file writable.
	for i, rev := range []string{"@=" + shelf, "#have"} {
		copied := filepath.Join(dir, strconv.Itoa(i))
		if _, err := c.run("print", "-q", "-o", copied, fileSpec(depotFile)+rev); err != nil {
			continue
		}
		if stored, err := os.ReadFile(copied); err == nil && bytes.Equal(local, stored) {
			return true, nil
		}
	}
	return false, nil
}

// ReopenToOrigins moves open files back to the changelists they came from.
func (c *Client) ReopenToOrigins(origins map[string]OriginCL) error {
	groups := map[OriginCL][]string{}
	for file, origin := range origins {
		groups[origin] = append(groups[origin], file)
	}
	targets := make(map[string]string, len(origins))
	for origin, files := range groups {
		target := origin.ID
		if target != "default" && !c.pendingChangeExists(target) {
			created, err := c.CreateChange(origin.Description)
			if err != nil {
				return fmt.Errorf("recreate CL %s: %w", origin.ID, err)
			}
			target = created
		}
		if _, err := c.ReopenFiles(target, files); err != nil {
			return fmt.Errorf("reopen: %w", err)
		}
		for _, file := range files {
			targets[file] = target
		}
	}
	if len(targets) == 0 {
		return nil
	}
	open, err := c.openedChanges("")
	if err != nil {
		return err
	}
	for file, target := range targets {
		if open[file] != target {
			return fmt.Errorf("%s could not be moved back to CL %s", clientBase(file), target)
		}
	}
	return nil
}

// DiscardUndo deletes an undo snapshot's shelf and its now-empty changelist.
func (c *Client) DiscardUndo(ctx context.Context, undoCL string) error {
	if _, err := c.runContext(ctx, "shelve", "-d", "-c", undoCL); err != nil {
		return fmt.Errorf("delete undo shelf: %w", err)
	}
	_, err := c.runContext(ctx, "change", "-d", undoCL)
	return err
}

// openedChanges maps each client file open in this workspace to its changelist,
// limited to one changelist unless clID is empty.
func (c *Client) openedChanges(clID string) (map[string]string, error) {
	args := []string{"opened"}
	if clID != "" {
		args = append(args, "-c", clID)
	}
	out, err := c.runZtag(args...)
	if err != nil {
		if strings.Contains(err.Error(), "not opened") {
			return nil, nil
		}
		return nil, err
	}
	changes := map[string]string{}
	for _, r := range parseZtag(out) {
		if r["clientFile"] != "" {
			changes[r["clientFile"]] = r["change"]
		}
	}
	return changes, nil
}

func clientBase(path string) string {
	return path[strings.LastIndex(path, "/")+1:]
}

func (c *Client) pendingChangeExists(clID string) bool {
	if _, err := strconv.Atoi(clID); err != nil {
		return false
	}
	out, err := c.runZtag("change", "-o", clID)
	if err != nil {
		return false
	}
	for _, r := range parseZtag(out) {
		if r["Status"] == "pending" {
			return true
		}
	}
	return false
}
