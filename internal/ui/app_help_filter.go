package ui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
)

// helpPosition is the highlighted binding, counted from 1, and how many there are.
func (a *App) helpPosition() (position, total int) {
	total = len(a.helpBindingLines())
	return min(a.helpCursor+1, total), total
}

// helpBindingLines is the content line of each binding, skipping headings and spacing.
func (a *App) helpBindingLines() []int {
	var lines []int
	line := 0
	for i, row := range a.helpRowsFor(a.helpFilter.Value()) {
		if row.section {
			if i > 0 {
				line++
			}
		} else {
			lines = append(lines, line)
		}
		line++
	}
	return lines
}

// moveHelpCursor highlights another binding and scrolls it into view.
func (a *App) moveHelpCursor(delta int) {
	// The bindings can change while help is open, such as when files finish loading.
	a.helpViewport.SetContent(a.helpContent())
	lines := a.helpBindingLines()
	a.helpCursor = max(0, min(a.helpCursor+delta, len(lines)-1))
	if a.helpCursor == 0 {
		a.helpViewport.GotoTop() // keeps the first heading visible
		return
	}
	line, top, height := lines[a.helpCursor], a.helpViewport.YOffset(), a.helpViewport.Height()
	if line < top {
		a.helpViewport.SetYOffset(line)
	} else if line >= top+height {
		a.helpViewport.SetYOffset(line - height + 1)
	}
}

// helpFilterChanged shows the new matches from the top.
func (a *App) helpFilterChanged() {
	a.helpCursor = 0
	a.refreshHelp()
}

func (a *App) refreshHelp() {
	a.helpViewport.SetWidth(max(1, a.wideWidth(90)-2))
	height := max(1, min(a.height-3, a.height*3/4-2))
	rows := len(strings.Split(a.helpContentFor(""), "\n"))
	height = min(height, rows)
	if a.helpFilter.Value() != "" {
		height = max(1, min(height-2, a.height-5))
	}
	a.helpViewport.SetHeight(max(1, height))
	a.helpViewport.SetContent(a.helpContent())
	a.helpViewport.SetYOffset(a.helpViewport.YOffset())
	a.moveHelpCursor(0)
}

func (a *App) handleHelpKey(key tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch key.String() {
	case "esc":
		if a.helpFilter.Value() != "" {
			a.helpFilter.SetValue("")
			a.helpFilterChanged()
			return a, nil
		}
		a.showHelp = false
		a.updateFocus()
		a.helpFilter.Blur()
		return a, nil
	case "ctrl+c":
		a.showHelp = false
		a.updateFocus()
		a.helpFilter.Blur()
		return a, nil
	case "enter":
		run, ok := a.highlightedHelpKey()
		a.showHelp = false
		a.updateFocus()
		a.helpFilter.Blur()
		if !ok {
			return a, nil
		}
		return a.handleKey(run)
	case "?":
		if a.helpFilter.Value() == "" {
			a.showHelp = false
			a.updateFocus()
			a.helpFilter.Blur()
			return a, nil
		}
	case "up":
		a.moveHelpCursor(-1)
		return a, nil
	case "down":
		a.moveHelpCursor(1)
		return a, nil
	case "pgup":
		a.moveHelpCursor(-a.helpViewport.Height())
		return a, nil
	case "pgdown":
		a.moveHelpCursor(a.helpViewport.Height())
		return a, nil
	case "home":
		a.moveHelpCursor(-a.helpCursor)
		return a, nil
	case "end":
		a.moveHelpCursor(len(a.helpBindingLines()))
		return a, nil
	}
	previous := a.helpFilter.Value()
	var cmd tea.Cmd
	a.helpFilter, cmd = a.helpFilter.Update(key)
	if a.helpFilter.Value() != previous {
		a.helpFilterChanged()
	}
	return a, cmd
}

// highlightedHelpKey returns the key press for the highlighted binding, so the
// help window doubles as an action menu. Ranges and help's own keys are not runnable.
func (a *App) highlightedHelpKey() (tea.KeyPressMsg, bool) {
	position, _ := a.helpPosition()
	binding := 0
	for _, row := range a.helpRowsFor(a.helpFilter.Value()) {
		if row.section {
			continue
		}
		binding++
		if binding == position {
			return helpRowKey(row.k)
		}
	}
	return tea.KeyPressMsg{}, false
}

func helpRowKey(keys string) (tea.KeyPressMsg, bool) {
	key, _, _ := strings.Cut(keys, " / ")
	switch key {
	case "space":
		return tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}, true
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}, true
	case "tab":
		return tea.KeyPressMsg{Code: tea.KeyTab}, true
	case "esc", "?", "x":
		return tea.KeyPressMsg{}, false
	}
	runes := []rune(key)
	if len(runes) != 1 {
		return tea.KeyPressMsg{}, false
	}
	return tea.KeyPressMsg{Code: runes[0], Text: key}, true
}
