package panes

import (
	"strings"

	"charm.land/bubbles/v2/viewport"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func cursorStyle(focused bool) lipgloss.Style {
	if focused {
		return styleCursor
	}
	return styleCursor.UnsetBackground()
}

// FuzzyMatch reports whether pattern is a case-insensitive subsequence of s.
func FuzzyMatch(pattern, s string) bool {
	if pattern == "" {
		return true
	}
	patternRunes := []rune(strings.ToLower(pattern))
	pi := 0
	for _, r := range strings.ToLower(s) {
		if r == patternRunes[pi] {
			pi++
			if pi == len(patternRunes) {
				return true
			}
		}
	}
	return false
}

// InjectTitle replaces the top border line of a rendered lipgloss box with
// a lazygit-style titled border: ╭───[N]─Name──────────╮
// InjectTitle titles a popup box.
func InjectTitle(rendered, num, name string, paneWidth int, focused bool) string {
	return readableLabels(injectTitle(rendered, num, name, paneWidth, focused), 0, focused)
}

// InjectFooter puts text on the bottom border of a popup box.
func InjectFooter(rendered, text string, focused bool) string {
	return readableLabels(injectFooter(rendered, text, focused), -1, focused)
}

// readableLabels draws the text on one border line in the normal text color.
// Pane titles may fade into the border, but an unfocused popup box carries hints
// and warnings that have to stay legible.
func readableLabels(rendered string, line int, focused bool) string {
	if focused {
		return rendered
	}
	lines := strings.Split(rendered, "\n")
	if line < 0 {
		line = len(lines) - 1
	}
	border := lipgloss.NewStyle().Foreground(theme.Border)
	isBorder := func(r rune) bool { return strings.ContainsRune("╭╮╰╯─", r) }
	var out strings.Builder
	rest := ansi.Strip(lines[line])
	for rest != "" {
		n := strings.IndexFunc(rest, func(r rune) bool { return !isBorder(r) })
		if n < 0 {
			n = len(rest)
		}
		if n > 0 {
			out.WriteString(border.Render(rest[:n]))
			rest = rest[n:]
			continue
		}
		if n = strings.IndexFunc(rest, isBorder); n < 0 {
			n = len(rest)
		}
		out.WriteString(rest[:n])
		rest = rest[n:]
	}
	lines[line] = out.String()
	return strings.Join(lines, "\n")
}

// TitleWithHint puts a hint at the right end of a title for a box of the given
// width, or drops it when both do not fit.
func TitleWithHint(title, hint string, width int) string {
	gap := width - 4 - lipgloss.Width(title) - lipgloss.Width(hint)
	if gap < 1 {
		return title
	}
	return title + strings.Repeat("─", gap) + hint
}

// InjectScrollbar draws a scroll thumb over the right border when content is taller than the view.
func InjectScrollbar(rendered string, offset, visible, total int) string {
	lines := strings.Split(rendered, "\n")
	track := min(visible, len(lines)-2)
	if track < 1 || total <= visible {
		return rendered
	}
	size := max(1, track*visible/total)
	start := (track - size) * offset / (total - visible)
	for i := range size {
		row := 1 + start + i
		if row >= len(lines)-1 {
			break
		}
		if at := strings.LastIndex(lines[row], "│"); at >= 0 {
			lines[row] = lines[row][:at] + "▐" + lines[row][at+len("│"):]
		}
	}
	return strings.Join(lines, "\n")
}

func injectFooter(rendered, text string, focused bool) string {
	lines := strings.Split(rendered, "\n")
	if len(lines) == 0 {
		return rendered
	}
	last := lines[len(lines)-1]
	measuredW := lipgloss.Width(last)
	if measuredW < 3 {
		return rendered
	}

	color := theme.Border
	if focused {
		color = theme.Accent
	}
	style := lipgloss.NewStyle().Foreground(color)

	label := ansi.Truncate(text+"─", measuredW-2, "…")
	dashCount := measuredW - 2 - lipgloss.Width(label)
	if dashCount < 0 {
		dashCount = 0
	}
	lines[len(lines)-1] = style.Render("╰" + strings.Repeat("─", dashCount) + label + "╯")
	return strings.Join(lines, "\n")
}

func injectTitle(rendered, num, name string, paneWidth int, focused bool) string {
	lines := strings.Split(rendered, "\n")
	if len(lines) == 0 {
		return rendered
	}

	// Measure the actual rendered top border line so the replacement is
	// always exactly the right width, regardless of what the caller passes.
	measuredW := lipgloss.Width(lines[0])
	if measuredW > 0 {
		paneWidth = measuredW
	}

	color := theme.Border
	if focused {
		color = theme.Accent
	}
	style := lipgloss.NewStyle().Foreground(color)

	var label string
	if num == "" {
		label = "─" + name
	} else {
		label = "─[" + num + "]─" + name
	}
	innerW := max(0, paneWidth-2)
	label = ansi.Truncate(label, innerW, "…")
	dashCount := max(0, innerW-lipgloss.Width(label))
	top := style.Render("╭" + label + strings.Repeat("─", dashCount) + "╮")

	lines[0] = top
	return strings.Join(lines, "\n")
}

// newViewport disables horizontal scrolling because pane content is already wrapped to the pane width.
func newViewport(opts ...viewport.Option) viewport.Model {
	vp := viewport.New(opts...)
	vp.KeyMap.Left.SetEnabled(false)
	vp.KeyMap.Right.SetEnabled(false)
	return vp
}
