package panes

import (
	"strings"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
)

// CmdLogHeight is the outer height the log pane normally gets.
const CmdLogHeight = 6 // top border + 4 content lines + bottom border

const cmdLogMaxEntries = 100

// logEntry is one command result with optional detail lines (e.g. file paths).
type logEntry struct {
	lines []string
}

// CmdLogPane shows a scrollable log of p4 commands and their results.
type CmdLogPane struct {
	entries  []logEntry
	viewport viewport.Model
	focused  bool
	width    int
	height   int
}

func NewCmdLogPane() *CmdLogPane {
	vp := newViewport(viewport.WithWidth(80), viewport.WithHeight(CmdLogHeight-2))
	return &CmdLogPane{viewport: vp, height: CmdLogHeight}
}

func (p *CmdLogPane) SetSize(w, h int) {
	p.width, p.height = w, h
	p.viewport.SetHeight(max(1, h-2))
	p.viewport.SetWidth(w - 2)
	p.rebuildContent()
	if !p.focused {
		p.viewport.GotoBottom()
	}
}

func (p *CmdLogPane) SetFocused(f bool) { p.focused = f }

// Add appends a new entry. Optional detail strings are shown indented below the summary line.
func (p *CmdLogPane) Add(cmd, result string, details ...string) {
	summary := styleCmdLogCmd.Render(cmd)
	if result != "" {
		summary += styleCmdLogOut.Render(" → " + result)
	}
	entry := logEntry{lines: []string{summary}}
	for _, d := range details {
		entry.lines = append(entry.lines, styleCmdLogOut.Render("  "+d))
	}
	p.entries = append(p.entries, entry)
	if len(p.entries) > cmdLogMaxEntries {
		p.entries = p.entries[len(p.entries)-cmdLogMaxEntries:]
	}
	p.rebuildContent()
	if !p.focused {
		p.viewport.GotoBottom()
	}
}

func (p *CmdLogPane) rebuildContent() {
	if len(p.entries) == 0 {
		p.viewport.SetContent(styleCmdLogOut.Render("no commands yet"))
		return
	}
	var all []string
	for _, e := range p.entries {
		all = append(all, e.lines...)
	}
	p.viewport.SetContent(strings.Join(all, "\n"))
}

func (p *CmdLogPane) Update(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	p.viewport, cmd = p.viewport.Update(msg)
	return cmd
}

func (p *CmdLogPane) View() string {
	innerW := p.width - 2
	if innerW < 1 {
		innerW = 1
	}
	rendered := styleBlurBorder.Width(innerW + 2).Height(max(3, p.height)).Render(p.viewport.View())
	return injectTitle(rendered, "", "Log", p.width, false)
}
