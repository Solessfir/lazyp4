package panes

import (
	"path/filepath"
	"strings"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// DiffPane shows colorized p4 diff output for the selected file.
type DiffPane struct {
	viewport viewport.Model
	raw      string // stored so we can rewrap on resize
	focused  bool
	title    string // what the main view is showing, e.g. "Diff · README.md"
	plain    bool   // raw holds a file preview, shown without diff colors
	root     string // workspace root, trimmed from local paths in file headers
	width    int
	height   int
}

// NewDiffPane creates an empty diff pane.
func NewDiffPane() *DiffPane {
	vp := newViewport(viewport.WithWidth(80), viewport.WithHeight(20))
	return &DiffPane{viewport: vp}
}

// SetSize updates dimensions.
func (p *DiffPane) SetSize(w, h int) {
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
	p.viewport.SetWidth(innerW)
	p.viewport.SetHeight(innerH)
	if p.raw != "" {
		p.rerender()
	}
}

// SetFocused toggles focus highlight.
func (p *DiffPane) SetFocused(f bool) {
	p.focused = f
}

// SetTitle names what the main view is showing.
func (p *DiffPane) SetTitle(title string) { p.title = title }

// SetContent replaces the diff text.
func (p *DiffPane) SetContent(raw string) {
	p.plain = false
	p.raw = raw
	p.rerender()
	p.viewport.GotoTop()
}

// SetLocalRoot sets the workspace root that diff headers show paths relative to.
func (p *DiffPane) SetLocalRoot(root string) { p.root = root }

// SetText shows plain text, such as a file preview, without diff colors.
func (p *DiffPane) SetText(raw string) {
	p.SetContent(raw)
	p.plain = true
	p.rerender()
}

func (p *DiffPane) rerender() {
	if p.plain {
		p.viewport.SetContent(ansi.Hardwrap(expandTabs(p.raw), p.viewport.Width(), true))
		p.viewport.SetYOffset(p.viewport.YOffset())
		return
	}
	p.viewport.SetContent(colorize(relativeHeaders(p.raw, p.root), p.viewport.Width()))
	p.viewport.SetYOffset(p.viewport.YOffset())
}

// Init satisfies tea.Model.
func (p *DiffPane) Init() tea.Cmd { return nil }

// Update handles scrolling.
func (p *DiffPane) Update(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	p.viewport, cmd = p.viewport.Update(msg)
	return cmd
}

// View renders the pane.
func (p *DiffPane) View() string {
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
	title := p.title
	if title == "" {
		title = "Main"
	}
	return injectTitle(rendered, "", title, p.width, p.focused)
}

// colorize wraps unified diff lines without losing their contents or colors.
func colorize(raw string, maxWidth int) string {
	lines := strings.Split(raw, "\n")
	var sb strings.Builder
	for i, line := range lines {
		line = strings.TrimSuffix(line, "\r")
		// File headers carry a tab-separated timestamp that only adds wrapping noise.
		if strings.HasPrefix(line, "+++ ") || strings.HasPrefix(line, "--- ") {
			if tab := strings.IndexByte(line, '\t'); tab >= 0 {
				line = line[:tab]
			}
		}
		// Expand tabs before wrapping so indentation has a stable cell width.
		if strings.ContainsRune(line, '\t') {
			parts := strings.Split(line, "\t")
			line = parts[0]
			for _, part := range parts[1:] {
				line += strings.Repeat(" ", 8-ansi.StringWidth(line)%8) + part
			}
		}
		wrapped := ansi.Hardwrap(line, maxWidth, true)
		var colored string
		switch {
		case strings.HasPrefix(line, "==== ") || strings.HasPrefix(line, "+++ ") || strings.HasPrefix(line, "--- "):
			colored = styleDiffHdr.Render(wrapped)
		case strings.HasPrefix(line, "@@"):
			if end := strings.Index(line[2:], "@@"); end >= 0 {
				end += 4
				colored = ansi.Hardwrap(styleDiffHunk.Render(line[:end])+styleDiffCtx.Render(line[end:]), maxWidth, true)
			} else {
				colored = styleDiffHunk.Render(wrapped)
			}
		case strings.HasPrefix(line, "+"):
			colored = styleDiffAdd.Render(wrapped)
		case strings.HasPrefix(line, "-"):
			colored = styleDiffDel.Render(wrapped)
		default:
			colored = wrapped
		}
		sb.WriteString(colored)
		if i < len(lines)-1 {
			sb.WriteByte('\n')
		}
	}
	return sb.String()
}

func expandTabs(s string) string {
	if !strings.ContainsRune(s, '\t') {
		return s
	}
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		parts := strings.Split(line, "\t")
		line = parts[0]
		for _, part := range parts[1:] {
			line += strings.Repeat(" ", 8-ansi.StringWidth(line)%8) + part
		}
		lines[i] = line
	}
	return strings.Join(lines, "\n")
}

// relativeHeaders shortens local paths in "+++" headers to workspace-relative
// ones, so deep workspace roots do not wrap every diff header.
func relativeHeaders(raw, root string) string {
	root = strings.TrimRight(filepath.ToSlash(root), "/")
	if root == "" || !strings.Contains(raw, "+++ ") {
		return raw
	}
	lines := strings.Split(raw, "\n")
	for i, line := range lines {
		rest, ok := strings.CutPrefix(line, "+++ ")
		if !ok {
			continue
		}
		path, tail, hasTail := strings.Cut(rest, "\t")
		if rel, ok := strings.CutPrefix(filepath.ToSlash(path), root+"/"); ok {
			lines[i] = "+++ " + rel
			if hasTail {
				lines[i] += "\t" + tail
			}
		}
	}
	return strings.Join(lines, "\n")
}
