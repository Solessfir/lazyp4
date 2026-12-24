package panes

import (
	"crypto/md5"
	"fmt"
	"image/color"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/lucasb-eyer/go-colorful"

	"github.com/solessfir/lazyp4/internal/p4"
)

// LogPane displays p4 filelog output with cursor-based entry selection.
type LogPane struct {
	viewport     viewport.Model
	entries      []p4.FilelogEntry
	cursor       int
	entryOffsets []int // viewport line where each entry starts
	focused      bool
	scope        string // path the history is filtered to; empty = whole stream
	width        int
	height       int
	innerW       int    // width - 2, used for word-wrap
	titleNum     string // section number shown in header, e.g. "5"
	titleName    string // section name shown in header, e.g. "History"
	currentCL    string // CL the workspace is currently synced to
	byWorkspace  bool   // name changes by workspace instead of user
}

var (
	styleLogMeta = lipgloss.NewStyle().Faint(true)
)

// NewLogPane creates an empty log pane with the given section number and name.
func NewLogPane(num, name string) *LogPane {
	vp := newViewport(viewport.WithWidth(80), viewport.WithHeight(20))
	return &LogPane{viewport: vp, titleNum: num, titleName: name}
}

// SetByWorkspace names changes by the workspace they came from, for teams that share one account.
func (p *LogPane) SetByWorkspace(on bool) {
	p.byWorkspace = on
	p.rerender()
}

// SetSize updates dimensions.
func (p *LogPane) SetSize(w, h int) {
	p.width = w
	p.height = h
	innerW := w - 2
	innerH := h - 2
	if innerW < 1 {
		innerW = 1
	}
	if innerH < 1 {
		innerH = 1
	}
	p.innerW = innerW
	p.viewport.SetWidth(innerW)
	p.viewport.SetHeight(innerH)
	if len(p.entries) > 0 {
		p.rerender()
		p.scrollToCursor()
	}
}

// SetFocused toggles focus highlight and re-renders the cursor.
func (p *LogPane) SetFocused(f bool) {
	p.focused = f
	p.rerender()
}

// SetScope names the path the history is filtered to; empty means the whole stream.
func (p *LogPane) SetScope(scope string) { p.scope = scope }

// Scope returns the path the history is filtered to.
func (p *LogPane) Scope() string { return p.scope }

// ScrollOffset returns the viewport's top line offset.
func (p *LogPane) ScrollOffset() int { return p.viewport.YOffset() }

// SetCursorByLine moves the cursor to the entry that contains the given viewport line.
func (p *LogPane) JumpTop() {
	p.cursor = 0
	p.rerender()
	p.scrollToCursor()
}
func (p *LogPane) JumpBottom() {
	if len(p.entries) > 0 {
		p.cursor = len(p.entries) - 1
		p.rerender()
		p.scrollToCursor()
	}
}

func (p *LogPane) SetCursorByLine(line int) {
	absLine := p.viewport.YOffset() + line
	// Find the last entry whose offset is <= absLine.
	idx := 0
	for i, off := range p.entryOffsets {
		if off <= absLine {
			idx = i
		}
	}
	if idx != p.cursor {
		p.cursor = idx
		p.rerender()
		p.scrollToCursor()
	}
}

// SelectedChange returns the CL number of the currently selected entry, or "".
func (p *LogPane) SelectedChange() string {
	if len(p.entries) == 0 || p.cursor >= len(p.entries) {
		return ""
	}
	return p.entries[p.cursor].Change
}

// SetCurrentCL sets the highest CL represented by the workspace have revisions.
func (p *LogPane) SetCurrentCL(cl string) {
	p.currentCL = cl
	p.rerender()
}

// SetEntries replaces the displayed log entries, preserving the selected CL when possible.
func (p *LogPane) SetEntries(entries []p4.FilelogEntry) {
	prevCL := p.SelectedChange()
	p.entries = entries
	p.cursor = 0
	if prevCL != "" {
		for i, e := range entries {
			if e.Change == prevCL {
				p.cursor = i
				break
			}
		}
	}
	w := p.innerW
	if w <= 0 {
		w = p.viewport.Width()
	}
	content, offsets := buildLogContent(entries, p.cursor, w, p.focused, p.currentCL, p.byWorkspace)
	p.entryOffsets = offsets
	p.viewport.SetContent(content)
	p.scrollToCursor()
}

// Init satisfies tea.Model.
func (p *LogPane) Init() tea.Cmd { return nil }

// Update handles j/k cursor movement and viewport scrolling.
func (p *LogPane) Update(msg tea.Msg) tea.Cmd {
	switch m := msg.(type) {
	case tea.MouseWheelMsg:
		switch m.Button {
		case tea.MouseWheelUp:
			if p.cursor > 0 {
				p.cursor--
				p.rerender()
				p.scrollToCursor()
			}
			return nil
		case tea.MouseWheelDown:
			if p.cursor < len(p.entries)-1 {
				p.cursor++
				p.rerender()
				p.scrollToCursor()
			}
			return nil
		}
	case tea.KeyPressMsg:
		switch m.String() {
		case "j", "down":
			if p.cursor < len(p.entries)-1 {
				p.cursor++
				p.rerender()
				p.scrollToCursor()
			}
			return nil
		case "k", "up":
			if p.cursor > 0 {
				p.cursor--
				p.rerender()
				p.scrollToCursor()
			}
			return nil
		}
	}
	var cmd tea.Cmd
	p.viewport, cmd = p.viewport.Update(msg)
	return cmd
}

// View renders the pane.
func (p *LogPane) View() string {
	border := styleBlurBorder
	if p.focused {
		border = styleFocusBorder
	}
	innerW := p.width - 2
	innerH := p.height - 2
	if innerW < 1 {
		innerW = 1
	}
	if innerH < 1 {
		innerH = 1
	}
	rendered := border.Width(innerW + 2).Height(innerH + 2).Render(p.viewport.View())
	title := p.titleName
	if p.scope != "" {
		title += " · " + p.scope
	}
	rendered = injectTitle(rendered, p.titleNum, title, p.width, p.focused)
	if len(p.entries) > 0 {
		label := fmt.Sprintf("%d of %d", p.cursor+1, len(p.entries))
		if ansi.StringWidth(label)+2 <= innerW {
			rendered = injectFooter(rendered, label, p.focused)
		}
	}
	return rendered
}

func (p *LogPane) rerender() {
	w := p.innerW
	if w <= 0 {
		w = p.viewport.Width()
	}
	content, offsets := buildLogContent(p.entries, p.cursor, w, p.focused, p.currentCL, p.byWorkspace)
	p.entryOffsets = offsets
	p.viewport.SetContent(content)
}

func (p *LogPane) scrollToCursor() {
	if p.cursor >= len(p.entryOffsets) {
		return
	}
	line := p.entryOffsets[p.cursor]
	if line < p.viewport.YOffset() {
		p.viewport.SetYOffset(line)
	} else if line >= p.viewport.YOffset()+p.viewport.Height() {
		p.viewport.SetYOffset(line - p.viewport.Height() + 1)
	}
}

// buildLogContent renders all entries and returns the content string plus
// a slice of viewport line offsets (one per entry) for cursor scrolling.
func buildLogContent(entries []p4.FilelogEntry, cursor, width int, focused bool, currentCL string, byWorkspace bool) (string, []int) {
	if len(entries) == 0 {
		return styleLogMeta.Render("No history"), nil
	}
	width = max(1, width)
	var sb strings.Builder
	offsets := make([]int, len(entries))
	line := 0
	have, _ := strconv.Atoi(currentCL)
	// Wide panes (half or full screen) show the full author and the date, as
	// lazygit does, since who submitted a change is often why you look at it.
	wide := width >= 60
	maxAuthorW := 16
	if byWorkspace {
		maxAuthorW = 24
	}
	authorW, changeW, dated := 0, 0, false
	for _, e := range entries {
		authorW = max(authorW, min(maxAuthorW, ansi.StringWidth(changeAuthor(e, byWorkspace))))
		changeW = max(changeW, len(e.Change))
		dated = dated || e.Date != ""
	}
	for i, e := range entries {
		name := changeAuthor(e, byWorkspace)
		offsets[i] = line
		base := lipgloss.NewStyle()
		if i == cursor {
			base = cursorStyle(focused)
		}
		idColor := theme.Add
		if change, err := strconv.Atoi(e.Change); have > 0 && err == nil && change > have {
			idColor = theme.Accent
		}
		author := shortAuthor(name)
		if byWorkspace {
			// Workspaces are often named like team_anna, where the first letters alone say little.
			author = shortAuthor(strings.NewReplacer("_", " ", "-", " ", ".", " ").Replace(name))
		}
		if wide {
			author = ansi.Truncate(name, authorW, "…")
			author += strings.Repeat(" ", max(0, authorW-ansi.StringWidth(author)))
		}
		marker := "○"
		if e.Change == currentCL {
			marker = "●"
		}
		id := fmt.Sprintf("CL %-*s", changeW, e.Change)
		if wide && dated {
			// Dates come as "02 Jan 2006 15:04"; the day is enough in a list.
			date := e.Date
			if len(date) > 11 {
				date = date[:11]
			}
			id += fmt.Sprintf(" %-11s", date)
		}
		prefix := base.Foreground(idColor).Render(id) + base.Render(" ") +
			base.Foreground(authorColor(name)).Render(author+" "+marker) + base.Render(" ")
		prefixWidth := ansi.StringWidth(prefix)
		desc := strings.TrimSpace(e.Description)
		if prefixWidth >= width {
			if line > 0 {
				sb.WriteByte('\n')
			}
			sb.WriteString(ansi.Truncate(prefix, width, "…"))
			line++
			prefixWidth = min(2, width-1)
			prefix = base.Render(strings.Repeat(" ", prefixWidth))
		}
		rows := strings.Split(ansi.Wrap(desc, max(1, width-prefixWidth), ""), "\n")
		for j, text := range rows {
			row := prefix + base.Render(text)
			if j > 0 {
				row = base.Render(strings.Repeat(" ", min(prefixWidth, width-1)) + text)
			}
			row = ansi.Truncate(row, width, "…")
			row += base.Render(strings.Repeat(" ", max(0, width-ansi.StringWidth(row))))
			if line > 0 {
				sb.WriteByte('\n')
			}
			sb.WriteString(row)
			line++
		}
	}
	return sb.String(), offsets
}

// changeAuthor is the name shown for a change.
func changeAuthor(e p4.FilelogEntry, byWorkspace bool) string {
	if byWorkspace && e.Client != "" {
		return e.Client
	}
	return e.Author
}

func shortAuthor(author string) string {
	parts := strings.Fields(author)
	if len(parts) > 1 {
		author = string([]rune(parts[0])[:1]) + string([]rune(parts[1])[:1])
	}
	author = ansi.Truncate(author, 2, "")
	return author + strings.Repeat(" ", max(0, 2-ansi.StringWidth(author)))
}

// authorColor gives each author the same hue lazygit would, in softer shades
// that sit next to a muted terminal palette.
func authorColor(author string) color.Color {
	hash := md5.Sum([]byte(author))
	fraction := func(bytes []byte) float64 {
		sum := 0
		for _, b := range bytes {
			sum += int(b)
		}
		return float64(sum%100) / 100
	}
	c := colorful.Hsl(fraction(hash[0:4])*360, 0.35+0.2*fraction(hash[4:8]), 0.64+0.08*fraction(hash[8:12]))
	return lipgloss.Color(fmt.Sprintf("#%02x%02x%02x", uint8(c.R*255), uint8(c.G*255), uint8(c.B*255)))
}

// ContentRows is how many lines the pane would like to show, for sizing it to its content.
func (p *LogPane) ContentRows() int { return max(1, len(p.entries)) }
