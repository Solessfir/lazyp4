package ui

import (
	"os"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/solessfir/lazyp4/internal/p4"
	"github.com/solessfir/lazyp4/internal/ui/panes"
)

type toggleDoneMsg struct {
	id          uint64
	infoRequest uint64
	clientFile  string // set when the file was open before the toggle
	name        string
	command     string
	result      string
	changed     bool // the open file has local changes, so the user has to choose
	err         error
}

// cmdToggleFile adds the selected Browser file to Pending or takes it out again,
// like staging in lazygit. Folders only reconcile: checking one out could lock
// every exclusive asset in it, and closing one could revert a lot at once.
func (a *App) cmdToggleFile() tea.Cmd {
	sel := a.browserPane.SelectedEntry()
	if sel == nil {
		return nil
	}
	if sel.IsDir {
		local := a.browserLocalPath()
		if local == "" {
			return nil
		}
		a.status = "Reconciling..."
		return a.cmdReconcile(local)
	}
	if a.toggling {
		return nil
	}

	client := *a.client
	msg := toggleDoneMsg{id: a.opID, infoRequest: a.infoRequest, name: pathBase(sel.DepotPath)}
	f := a.openedFile(sel.DepotPath)
	if f == nil {
		a.toggling = true
		local, depotPath := sel.LocalPath, sel.DepotPath
		return a.withActivity("Opening file", func() tea.Msg {
			msg.command = "p4 reconcile/edit"
			if local == "" {
				if local, msg.err = client.WhereLocal(depotPath); msg.err != nil {
					return msg
				}
			}
			action, err := client.OpenForWork(local)
			msg.result, msg.err = "opened for "+string(action), err
			return msg
		})
	}

	msg.clientFile = f.ClientFile
	sourceCLs := a.sourceCLsForClientFiles([]string{f.ClientFile})
	cleanup := func() {
		for _, cl := range sourceCLs {
			_ = client.DeleteChange(cl)
		}
	}
	// Reverting a merge or move loses its record, which toggling back could not restore.
	refuse := f.NeedsResolve
	switch f.Action {
	case p4.ActionEdit, p4.ActionAdd:
	case p4.ActionDelete:
		// Restoring the depot file would overwrite one recreated at the same path.
		if _, err := os.Lstat(clientToLocal(a.client.Root, a.client.Workspace, f.ClientFile)); err == nil {
			refuse = true
		}
	default:
		refuse = true
	}
	if refuse {
		a.status = "Merged, moved or unresolved file - use d to discard it"
		return nil
	}

	a.toggling = true
	action := f.Action
	return a.withActivity("Closing file", func() tea.Msg {
		switch action {
		case p4.ActionAdd:
			msg.command, msg.result = "p4 revert -k", "no longer added, file kept"
			msg.err = client.CloseKeepingFile(msg.clientFile)
		case p4.ActionDelete:
			msg.command, msg.result = "p4 revert", "restored"
			_, msg.err = client.RevertFiles([]string{msg.clientFile})
		default:
			var closed bool
			closed, msg.err = client.CloseUnchanged(msg.clientFile)
			msg.command, msg.result = "p4 revert -a", "closed, nothing changed"
			msg.changed = msg.err == nil && !closed
		}
		if msg.err == nil && !msg.changed {
			cleanup()
		}
		return msg
	})
}

func (a *App) handleToggleDone(m toggleDoneMsg) (tea.Model, tea.Cmd) {
	a.toggling = false
	if m.changed {
		if m.id != a.opID || m.infoRequest != a.infoRequest || a.opRunning || a.modalHotkeys() != "" {
			a.status = m.name + " has local changes and stays open"
			return a, nil
		}
		a.confirm = &confirmModal{kind: confirmKindClose, files: []string{m.clientFile}}
		return a, nil
	}
	if m.err != nil {
		a.status = m.name + ": " + m.err.Error()
		a.cmdLog.Add(m.command+" "+m.name, "error: "+m.err.Error())
	} else {
		a.status = m.name + " " + m.result
		a.cmdLog.Add(m.command+" "+m.name, m.result)
	}
	return a, a.refresh()
}

func (a *App) cmdCloseKeepingFile(clientFile string) tea.Cmd {
	client := *a.client
	sourceCLs := a.sourceCLsForClientFiles([]string{clientFile})
	msg := toggleDoneMsg{clientFile: clientFile, name: pathBase(clientFile), command: "p4 revert -k", result: "closed, changes kept on disk"}
	return a.withActivity("Closing file", func() tea.Msg {
		if msg.err = client.CloseKeepingFile(clientFile); msg.err == nil {
			for _, cl := range sourceCLs {
				_ = client.DeleteChange(cl)
			}
		}
		return msg
	})
}

var closeChoices = []menuChoice{
	{"c", "Keep my changes on disk"},
	{"x", "Discard changes"},
	{" ", "Cancel"},
}

// handleCloseKey answers what to do with the changes of a file being taken out of Pending.
// Space is ignored, so a double press never picks an answer.
func (a *App) handleCloseKey(key tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	c := a.confirm
	last := len(closeChoices) - 1
	choice := c.cursor
	switch key.String() {
	case "j", "down", "tab":
		c.cursor = min(last, c.cursor+1)
		return a, nil
	case "k", "up", "shift+tab":
		c.cursor = max(0, c.cursor-1)
		return a, nil
	case "c":
		choice = 0
	case "x":
		choice = 1
	case "esc", "ctrl+c", "n", "N", "h":
		choice = last
	case "enter":
	default:
		return a, nil
	}
	if choice == last {
		a.confirm = nil
		a.status = "Cancelled"
		return a, nil
	}
	if a.opRunning {
		a.status = a.opName + " in progress"
		return a, nil
	}
	a.confirm = nil
	if choice == 1 {
		return a, a.cmdRevert(c.files, "")
	}
	return a, a.cmdCloseKeepingFile(c.files[0])
}

func (a *App) renderCloseModal() string {
	width := a.popupWidth(80)
	rows := menuRows(closeChoices, a.confirm.cursor, max(1, width-4))
	var note string
	switch a.confirm.cursor {
	case 0:
		note = "The file leaves its changelist and any lock is released. Press space on it again to reopen it with your changes."
	case 1:
		note = "The file goes back to the depot version. z undoes this."
	default:
		note = "The file stays open."
	}
	return a.renderModalBox(pathBase(a.confirm.files[0])+" has local changes", strings.Join(rows, "\n")+"\n\n"+note)
}

type menuChoice struct{ key, label string }

// menuRows renders a selectable list, with the row under cursor highlighted.
func menuRows(choices []menuChoice, cursor, width int) []string {
	rows := make([]string, len(choices))
	for i, choice := range choices {
		style := lipgloss.NewStyle()
		if i == cursor {
			style = style.Background(panes.Theme().CursorBg).Bold(true)
		}
		row := style.Foreground(panes.Theme().Info).Render(choice.key) + style.Render(" "+choice.label)
		row = ansiTruncate(row, width)
		rows[i] = row + style.Render(strings.Repeat(" ", max(0, width-lipgloss.Width(row))))
	}
	return rows
}

// browserToggleHint is the hotkey hint for space: what it does to the selection.
func (a *App) browserToggleHint() string {
	sel := a.browserPane.SelectedEntry()
	switch {
	case sel == nil || sel.IsDir:
		return "Reconcile"
	case a.openedFile(sel.DepotPath) != nil:
		return "Remove from Pending"
	}
	return "Add to Pending"
}
