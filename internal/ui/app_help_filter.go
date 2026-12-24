package ui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
)

func (a *App) helpPosition() (position, total int) {
	line := 0
	for i, row := range a.helpRowsFor(a.helpFilter.Value()) {
		if row.section {
			if i > 0 {
				line++
			}
		} else {
			total++
			if position == 0 && line >= a.helpViewport.YOffset() {
				position = total
			}
		}
		line++
	}
	return position, total
}

func (a *App) refreshHelp() {
	a.helpViewport.SetWidth(max(1, a.popupWidth(90)-2))
	height := max(1, min(a.height-3, a.height*3/4-2))
	rows := len(strings.Split(a.helpContentFor(""), "\n"))
	height = min(height, rows)
	if a.helpFilter.Value() != "" {
		height = max(1, min(height-2, a.height-5))
	}
	a.helpViewport.SetHeight(max(1, height))
	a.helpViewport.SetContent(a.helpContent())
	a.helpViewport.SetYOffset(a.helpViewport.YOffset())
}

func (a *App) handleHelpKey(key tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch key.String() {
	case "esc":
		if a.helpFilter.Value() != "" {
			a.helpFilter.SetValue("")
			a.refreshHelp()
			a.helpViewport.GotoTop()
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
		a.helpViewport.ScrollUp(1)
		return a, nil
	case "down":
		a.helpViewport.ScrollDown(1)
		return a, nil
	case "pgup":
		a.helpViewport.PageUp()
		return a, nil
	case "pgdown":
		a.helpViewport.PageDown()
		return a, nil
	case "home":
		a.helpViewport.GotoTop()
		return a, nil
	case "end":
		a.helpViewport.GotoBottom()
		return a, nil
	}
	previous := a.helpFilter.Value()
	var cmd tea.Cmd
	a.helpFilter, cmd = a.helpFilter.Update(key)
	if a.helpFilter.Value() != previous {
		a.refreshHelp()
		a.helpViewport.GotoTop()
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
		return tea.KeyPressMsg{Code: tea.KeyEnter}, false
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
