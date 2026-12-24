package ui

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"

	"github.com/solessfir/lazyp4/internal/p4"
	"github.com/solessfir/lazyp4/internal/ui/panes"
)

type editorDoneMsg struct{ err error }

// selectedLocalPath is the local path of the Browser or Pending selection, if it has one.
func (a *App) selectedLocalPath() string {
	switch a.active {
	case paneBrowser:
		if sel := a.browserPane.SelectedEntry(); sel != nil {
			return sel.LocalPath
		}
	case paneFileList:
		if f := a.fileList.SelectedFile(); f != nil {
			return clientToLocal(a.client.Root, a.client.Workspace, f.ClientFile)
		}
	}
	return ""
}

// cmdEditInEditor suspends the TUI while the user's editor has the selected file open.
func (a *App) cmdEditInEditor() tea.Cmd {
	path := a.selectedLocalPath()
	info, err := os.Stat(path)
	if path == "" || err != nil || info.IsDir() {
		a.status = "No local file selected"
		return nil
	}
	if f := a.selectedOpenedFile(); f != nil && p4.IsBinaryType(f.Type) {
		a.status = "Binary file - press o to open it with its default app"
		return nil
	}
	editor, err := editorCommand()
	if err != nil {
		a.status = err.Error()
		return nil
	}
	if info.Mode().Perm()&0o200 == 0 {
		a.status = "File is read-only until checked out (E)"
	}
	cmd := exec.Command(editor[0], append(editor[1:], path)...)
	return tea.ExecProcess(cmd, func(err error) tea.Msg { return editorDoneMsg{err: err} })
}

func (a *App) selectedOpenedFile() *p4.OpenedFile {
	if a.active == paneFileList {
		return a.fileList.SelectedFile()
	}
	if sel := a.browserPane.SelectedEntry(); sel != nil {
		return a.openedFile(sel.DepotPath)
	}
	return nil
}

// editorCommand splits $VISUAL or $EDITOR into a program and its arguments, such as "code --wait".
func editorCommand() ([]string, error) {
	for _, name := range []string{"VISUAL", "EDITOR"} {
		value := strings.TrimSpace(os.Getenv(name))
		if value == "" {
			continue
		}
		// Windows editor paths often contain spaces, so try the whole value first.
		if _, err := exec.LookPath(value); err == nil {
			return []string{value}, nil
		}
		if words := splitCommand(value); len(words) > 0 {
			return words, nil
		}
	}
	fallbacks := []string{"nvim", "vim", "nano", "vi"}
	if runtime.GOOS == "windows" {
		fallbacks = []string{"notepad"}
	}
	for _, name := range fallbacks {
		if _, err := exec.LookPath(name); err == nil {
			return []string{name}, nil
		}
	}
	return nil, errors.New("No editor found - set $EDITOR")
}

// splitCommand splits a command line at spaces outside quotes. Backslashes are
// literal, since Windows paths are full of them.
func splitCommand(line string) []string {
	var words []string
	var word strings.Builder
	var quote rune
	inWord := false
	for _, r := range line {
		switch {
		case quote != 0 && r == quote:
			quote = 0
		case quote == 0 && (r == '"' || r == '\''):
			quote, inWord = r, true
		case quote == 0 && unicode.IsSpace(r):
			if inWord {
				words = append(words, word.String())
				word.Reset()
				inWord = false
			}
		default:
			word.WriteRune(r)
			inWord = true
		}
	}
	if inWord {
		words = append(words, word.String())
	}
	return words
}

// cmdReconcileFolder reconciles the selected folder, or the folder holding the selected file.
func (a *App) cmdReconcileFolder() tea.Cmd {
	sel := a.browserPane.SelectedEntry()
	if sel == nil {
		return nil
	}
	target := a.browserLocalTarget()
	if !sel.IsDir {
		file, root := target, filepath.Clean(a.client.Root)
		target = func() (string, error) {
			path, err := file()
			if err != nil {
				return "", err
			}
			dir := filepath.Dir(path)
			// A file at the top level would silently scan the entire workspace, which can take very long.
			if dir == root {
				return "", errors.New("select the workspace root to reconcile everything")
			}
			return dir + string(filepath.Separator) + "...", nil
		}
		if sel.LocalPath != "" {
			if _, err := target(); err != nil {
				a.status = err.Error()
				return nil
			}
		}
	}
	a.status = "Reconciling folder..."
	return a.cmdReconcile(target)
}

// browserSwitchLabel names the tree that b switches to.
func (a *App) browserSwitchLabel() string {
	if a.browserPane.Mode() == panes.BrowserModeDepot {
		return "Show workspace"
	}
	return "Show depot"
}

func (a *App) browserSwitchHelp() string {
	if a.browserPane.Mode() == panes.BrowserModeDepot {
		return "Show workspace files (on your disk)"
	}
	return "Show depot files (on the server)"
}
