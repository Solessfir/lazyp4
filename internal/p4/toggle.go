package p4

import (
	"encoding/json"
	"errors"
	"strings"
)

// OpenForWork opens one local file however its state requires: reconcile picks
// add, edit or delete when it differs from the have revision, and an untouched
// file, which reconcile ignores, is checked out. It returns the resulting action.
func (c *Client) OpenForWork(localPath string) (Action, error) {
	if _, err := c.Reconcile(localPath); err != nil && !strings.Contains(err.Error(), "no file(s) to reconcile") {
		return "", err
	}
	if action, err := c.openedAction(localPath); err != nil || action != "" {
		return action, err
	}
	out, err := c.runZtag("edit", fileSpec(localPath))
	if err != nil {
		return "", err
	}
	action, err := c.openedAction(localPath)
	if err == nil && action == "" {
		// p4 exits successfully when it refuses a file, such as one locked by someone else or ignored.
		if message := ztagMessage(out); message != "" {
			return "", errors.New(message)
		}
		return "", errors.New("p4 did not open the file")
	}
	return action, err
}

// CloseUnchanged reverts an open file only if it matches the depot, and reports
// whether it is closed. The server compares, so unsaved work cannot be lost to a race.
func (c *Client) CloseUnchanged(clientFile string) (bool, error) {
	if err := c.RevertUnchangedPaths([]string{clientFile}); err != nil {
		return false, err
	}
	action, err := c.openedAction(clientFile)
	return err == nil && action == "", err
}

// CloseKeepingFile takes a file out of its changelist without touching it on disk.
func (c *Client) CloseKeepingFile(clientFile string) error {
	_, err := c.run("revert", "-k", fileSpec(clientFile))
	return err
}

// openedAction is the action a file is open with in this workspace, or "" when it is not open.
func (c *Client) openedAction(path string) (Action, error) {
	out, err := c.runZtag("opened", fileSpec(path))
	if err != nil {
		if strings.Contains(err.Error(), "not opened") {
			return "", nil
		}
		return "", err
	}
	for _, r := range parseZtag(out) {
		if r["action"] != "" {
			return Action(r["action"]), nil
		}
	}
	return "", nil
}

// ztagMessage is the first plain message in structured output, which parseZtag skips.
func ztagMessage(output string) string {
	decoder := json.NewDecoder(strings.NewReader(output))
	for decoder.More() {
		var fields map[string]any
		if decoder.Decode(&fields) != nil {
			break
		}
		if message, ok := fields["data"].(string); ok {
			return strings.TrimSpace(message)
		}
	}
	return ""
}
