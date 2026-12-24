package ui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/solessfir/lazyp4/internal/ui/panes"
)

// Screen modes, cycled with + and _ like lazygit: the focused side pane gets
// a third of the width, half of it, or the whole screen.
const (
	screenNormal = iota
	screenHalf
	screenFull
)

type rect struct{ x, y, w, h int }

func (r rect) contains(x, y int) bool {
	return r.w > 0 && r.h > 0 && x >= r.x && x < r.x+r.w && y >= r.y && y < r.y+r.h
}

// leftPanes is the order of the side panes under Status, top to bottom.
var leftPanes = [...]activePane{paneBrowser, paneFileList, paneStreams, paneShelved, paneLog}

// geometry is where every pane sits. It is comparable so relayout can skip
// resizing (and rewrapping) panes when nothing moved.
type geometry struct {
	status rect
	side   [len(leftPanes)]rect
	main   rect
	cmdLog rect
}

func (g geometry) sideRect(p activePane) (rect, bool) {
	for i, lp := range leftPanes {
		if lp == p {
			return g.side[i], true
		}
	}
	return rect{}, false
}

func isSidePane(p activePane) bool {
	for _, lp := range leftPanes {
		if lp == p {
			return true
		}
	}
	return false
}

// mainPane is what the right-hand main view shows: conflicts while resolving, else the diff.
func (a *App) mainPane() activePane {
	if a.active == paneResolve {
		return paneResolve
	}
	return paneDiff
}

// SetHistoryByWorkspace names changes in History by workspace instead of user.
func (a *App) SetHistoryByWorkspace(on bool) { a.log.SetByWorkspace(on) }

// SetConfigPath records where lazyp4.toml lives, for the Status details.
func (a *App) SetConfigPath(path string) { a.configPath = path }

// SetPendingRight moves Pending from the side column to the top of the right
// column, where long lists of binary files get the full width.
func (a *App) SetPendingRight(right bool) {
	a.pendingRight = right
	a.layoutValid = false
}

// pendingSlot is Pending's index in leftPanes.
const pendingSlot = 1

func (a *App) geometry() geometry {
	var g geometry
	width, contentH := a.width, max(1, a.height-1)

	if a.screenMode == screenFull {
		full := rect{0, 0, width, contentH}
		if r, ok := a.fullSideSlot(); ok {
			g.side[r] = full
		} else if a.active == paneCmdLog {
			g.cmdLog = full
		} else {
			g.main = full
		}
		return g
	}

	leftW := width / 3
	if a.screenMode == screenHalf && isSidePane(a.active) {
		leftW = width / 2
		if a.pendingRight && a.active == paneFileList {
			leftW = width / 4
		}
	}
	rightW := width - leftW
	logH := 0
	if a.showCmdLog {
		logH = min(panes.CmdLogHeight, contentH/2)
	}
	mainY := 0
	if a.pendingRight {
		// Pending is the main work surface in Perforce, with long lists of binary
		// files a diff cannot show, so it leads with two thirds of the column.
		pendH := min(max(3, (contentH-logH)*2/3), contentH-logH)
		g.side[pendingSlot] = rect{leftW, 0, rightW, pendH}
		mainY = pendH
	}
	g.main = rect{leftW, mainY, rightW, contentH - logH - mainY}
	g.cmdLog = rect{leftW, contentH - logH, rightW, logH}

	g.status = rect{0, 0, leftW, panes.StatusHeight}
	heights := a.sideHeights(contentH - panes.StatusHeight)
	y := panes.StatusHeight
	for i, h := range heights {
		if a.pendingRight && i == pendingSlot {
			continue
		}
		g.side[i] = rect{0, y, leftW, h}
		y += h
	}
	return g
}

// fullSideSlot is the index of the focused side pane in leftPanes, if any.
func (a *App) fullSideSlot() (int, bool) {
	for i, p := range leftPanes {
		if p == a.active && (p != paneStreams || a.showStreams) {
			return i, true
		}
	}
	return 0, false
}

// sideHeights sizes the side panes to their content, like lazygit: unfocused
// panes take what they need up to a share of the column, the focused pane may
// grow to fit its content, and spare rows go to the Browser.
func (a *App) sideHeights(avail int) [len(leftPanes)]int {
	var want, h [len(leftPanes)]int
	const minH = 3
	for i, p := range leftPanes {
		switch p {
		case paneBrowser:
			want[i] = a.browserPane.ContentRows() + 2
		case paneFileList:
			if !a.pendingRight {
				want[i] = a.fileList.ContentRows() + 2
			}
		case paneStreams:
			if a.showStreams {
				want[i] = min(a.streamsPane.ContentRows()+2, 10)
			}
		case paneShelved:
			want[i] = a.shelvedPane.PreferredHeight()
		case paneLog:
			want[i] = a.log.ContentRows() + 2
		}
		if want[i] > 0 {
			want[i] = max(want[i], minH)
		}
	}

	focused := -1
	for i, p := range leftPanes {
		if p == a.active && want[i] > 0 {
			focused = i
		}
	}
	share := max(minH, avail/5)
	used := 0
	for i := range h {
		if i == focused {
			continue
		}
		h[i] = min(want[i], share)
		used += h[i]
	}
	if focused >= 0 {
		h[focused] = max(min(want[focused], avail-used), min(minH, want[focused]))
		used += h[focused]
	}

	// Short terminal: shrink the unfocused panes, least important first.
	for _, i := range []int{4, 3, 2, 1, 0} {
		for used > avail && i != focused && h[i] > minH {
			h[i]--
			used--
		}
	}
	// Spare rows: grow panes that want more, then let the Browser take the rest,
	// since expanding folders is what fills it.
	for _, i := range []int{0, 1, 4, 3} {
		if spare := avail - used; spare > 0 && h[i] < want[i] {
			grow := min(spare, want[i]-h[i])
			h[i] += grow
			used += grow
		}
	}
	if spare := avail - used; spare > 0 {
		h[0] += spare
	}
	return h
}

func (a *App) relayout() {
	g := a.geometry()
	if g == a.layoutGeom && a.layoutValid {
		return
	}
	a.layoutGeom, a.layoutValid = g, true

	a.statusPane.SetWidth(g.status.w)
	for i, p := range leftPanes {
		r := g.side[i]
		if r.h == 0 {
			continue
		}
		switch p {
		case paneBrowser:
			a.browserPane.SetSize(r.w, r.h)
		case paneFileList:
			a.fileList.SetSize(r.w, r.h)
		case paneStreams:
			a.streamsPane.SetSize(r.w, r.h)
		case paneShelved:
			a.shelvedPane.SetSize(r.w, r.h)
		case paneLog:
			a.log.SetSize(r.w, r.h)
		}
	}
	if g.main.h > 0 {
		a.diff.SetSize(g.main.w, g.main.h)
		a.resolve.SetSize(g.main.w, g.main.h)
	}
	if g.cmdLog.w > 0 {
		a.cmdLog.SetSize(g.cmdLog.w, g.cmdLog.h)
	}
	a.refreshHelp()
}

// renderBody lays the panes out as geometry places them.
func (a *App) renderBody() string {
	a.relayout()
	g := a.layoutGeom
	view := func(p activePane) string {
		switch p {
		case paneBrowser:
			return a.browserPane.View()
		case paneFileList:
			return a.fileList.View()
		case paneStreams:
			a.streamsPane.SetActivity(a.streamActivityView())
			return a.streamsPane.View()
		case paneShelved:
			return a.shelvedPane.View()
		case paneLog:
			return a.log.View()
		case paneResolve:
			return a.resolve.View()
		case paneCmdLog:
			return a.cmdLog.View()
		}
		return a.diff.View()
	}
	clip := func(s string, h int) string {
		lines := strings.Split(s, "\n")
		if len(lines) > h {
			lines = lines[:h]
		}
		return strings.Join(lines, "\n")
	}

	var left []string
	if g.status.h > 0 {
		left = append(left, a.statusPane.View())
	}
	var right []string
	for i, p := range leftPanes {
		if g.side[i].h == 0 {
			continue
		}
		if a.pendingRight && i == pendingSlot {
			right = append(right, clip(view(p), g.side[i].h))
		} else {
			left = append(left, clip(view(p), g.side[i].h))
		}
	}
	if g.main.h > 0 {
		right = append(right, clip(view(a.mainPane()), g.main.h))
	}
	if g.cmdLog.h > 0 {
		right = append(right, clip(view(paneCmdLog), g.cmdLog.h))
	}
	switch {
	case len(left) == 0:
		return lipgloss.JoinVertical(lipgloss.Left, right...)
	case len(right) == 0:
		return lipgloss.JoinVertical(lipgloss.Left, left...)
	}
	return lipgloss.JoinHorizontal(lipgloss.Top,
		lipgloss.JoinVertical(lipgloss.Left, left...),
		lipgloss.JoinVertical(lipgloss.Left, right...))
}

// paneAt returns which pane contains the given screen coordinate.
func (a *App) paneAt(x, y int) activePane {
	a.relayout()
	if y >= a.height-1 {
		return -1 // hotkey bar, which clipped panes may reach under
	}
	g := a.layoutGeom
	if g.status.contains(x, y) {
		return paneStatus
	}
	for i, p := range leftPanes {
		if g.side[i].contains(x, y) {
			return p
		}
	}
	if g.cmdLog.contains(x, y) {
		return paneCmdLog
	}
	if g.main.contains(x, y) {
		return a.mainPane()
	}
	return -1
}

func (a *App) handleClick(x, y int) (tea.Model, tea.Cmd) {
	p := a.paneAt(x, y)
	if p < 0 {
		return a, nil
	}
	r, _ := a.layoutGeom.sideRect(p)
	contentY := y - r.y - 1
	if contentY >= r.h-2 {
		contentY = -1 // bottom border
	}
	a.active = p
	a.updateFocus()
	switch p {
	case paneBrowser:
		a.cancelBrowserNavigation()
		if contentY >= 0 {
			a.browserPane.SetCursor(a.browserPane.ScrollOffset() + contentY)
		}
	case paneFileList:
		if contentY >= 0 {
			a.fileList.SetCursor(a.fileList.ScrollOffset() + contentY)
		}
	case paneStreams:
		if contentY >= 0 {
			a.streamsPane.SetCursor(a.streamsPane.ScrollOffset() + contentY)
		}
		return a, nil
	case paneShelved:
		if contentY >= 0 {
			a.shelvedPane.SetCursor(a.shelvedPane.ScrollOffset() + contentY)
		}
	case paneLog:
		if contentY >= 0 {
			a.log.SetCursorByLine(contentY)
		}
	case paneStatus:
	default:
		return a, nil
	}
	return a, a.cmdSelectionDetails()
}

func (a *App) paneOrder() []activePane {
	order := []activePane{paneBrowser, paneFileList}
	if a.showStreams {
		order = append(order, paneStreams)
	}
	return append(order, paneShelved, paneLog, a.mainPane())
}

// selectedHistoryPath is the depot path of what Browser or Pending has selected.
func (a *App) selectedHistoryPath() string {
	switch a.active {
	case paneFileList:
		if f := a.fileList.SelectedFile(); f != nil {
			return f.DepotFile
		}
		return a.fileList.SelectedDepotPath()
	case paneBrowser:
		sel := a.browserPane.SelectedEntry()
		if sel == nil || sel.IsDir {
			return a.browserPane.SelectedPath()
		}
		if sel.Tracked {
			return sel.DepotPath
		}
	}
	return ""
}

// toggleHistoryScope filters History to the selected file or folder, or back
// to the whole stream when nothing new is selected.
func (a *App) toggleHistoryScope() tea.Cmd {
	path := a.selectedHistoryPath()
	if path == "" || path == a.historyScope {
		a.historyScope = ""
		a.log.SetScope("")
		if root := a.browserPane.RootPath(); root != "" {
			return a.cmdFilelogMax(depotWildcard(root), 100)
		}
		return nil
	}
	a.historyScope = path
	a.log.SetScope(historyScopeLabel(path))
	limit := 0
	if strings.HasSuffix(path, "/...") {
		limit = 100
	}
	return a.cmdFilelogMax(path, limit)
}

func historyScopeLabel(path string) string {
	path = strings.TrimSuffix(path, "/...")
	if i := strings.LastIndex(path, "/"); i >= 0 && i < len(path)-1 {
		return path[i+1:]
	}
	return path
}
