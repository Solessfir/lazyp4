package p4

import (
	"fmt"
	"strconv"
)

// UndoDescription marks the changelists lazyp4 creates to hold undo snapshots.
const UndoDescription = "lazyp4 undo"

// OriginCL is where a file was opened before an undoable action.
type OriginCL struct {
	ID          string // "default" or a changelist number
	Description string // used to recreate the changelist if it was deleted meanwhile
}

// ShelveForUndo moves files into a new changelist and shelves them, so a later
// revert of that changelist can be undone with RestoreUndo.
func (c *Client) ShelveForUndo(clientFiles []string) (string, error) {
	if len(clientFiles) == 0 {
		return "", fmt.Errorf("select files to snapshot")
	}
	clID, err := c.CreateChange(UndoDescription)
	if err != nil {
		return "", err
	}
	if _, err := c.ReopenFiles(clID, clientFiles); err != nil {
		return clID, err
	}
	if _, err := c.ShelveFiles(clID, clientFiles); err != nil {
		return clID, err
	}
	return clID, nil
}

// RestoreUndo unshelves an undo snapshot and reopens each file in its original
// changelist, recreating changelists that no longer exist, then drops the snapshot.
func (c *Client) RestoreUndo(undoCL string, origins map[string]OriginCL) error {
	// -f: a reverted add leaves its local file behind, which unshelve would refuse to replace.
	if _, err := c.run("unshelve", "-f", "-s", undoCL, "-c", undoCL); err != nil {
		return fmt.Errorf("unshelve: %w", err)
	}
	if err := c.ReopenToOrigins(origins); err != nil {
		return err
	}
	return c.DiscardUndo(undoCL)
}

// ReopenToOrigins moves files back to the changelists they came from.
func (c *Client) ReopenToOrigins(origins map[string]OriginCL) error {
	groups := map[OriginCL][]string{}
	for file, origin := range origins {
		groups[origin] = append(groups[origin], file)
	}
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
	}
	return nil
}

// DiscardUndo deletes an undo snapshot's shelf and its now-empty changelist.
func (c *Client) DiscardUndo(undoCL string) error {
	if _, err := c.run("shelve", "-d", "-c", undoCL); err != nil {
		return fmt.Errorf("delete undo shelf: %w", err)
	}
	return c.DeleteChange(undoCL)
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
