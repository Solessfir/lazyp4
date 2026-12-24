package panes

import (
	"image/color"

	"charm.land/lipgloss/v2"
)

// Palette holds the colors every pane draws with. ANSI indexes follow the
// terminal's own palette, so a themed terminal recolors lazyp4 too.
type Palette struct {
	Accent    color.Color // focused borders, folders, keys
	Secondary color.Color // changelist and shelf headers
	Border    color.Color // unfocused borders
	CursorBg  color.Color // selected row background
	Add       color.Color
	Edit      color.Color
	Delete    color.Color
	Conflict  color.Color
	Info      color.Color // hunks, activity, help keys
	Marked    color.Color // files marked for submit
	Filter    color.Color // filter bar
}

// DefaultPalette is lazyp4's built-in look.
func DefaultPalette() Palette {
	return Palette{
		Accent:    lipgloss.Color("4"),
		Secondary: lipgloss.Color("12"),
		Border:    lipgloss.Color("#44464f"),
		CursorBg:  lipgloss.Color("#292a2e"),
		Add:       lipgloss.Color("2"),
		Edit:      lipgloss.Color("3"),
		Delete:    lipgloss.Color("1"),
		Conflict:  lipgloss.Color("9"),
		Info:      lipgloss.Color("6"),
		Marked:    lipgloss.Color("10"),
		Filter:    lipgloss.Color("11"),
	}
}

var theme = DefaultPalette()

// Theme returns the active palette.
func Theme() Palette { return theme }

// SetTheme replaces the palette and rebuilds every pane style from it.
func SetTheme(p Palette) {
	theme = p
	buildStyles()
}

func init() { buildStyles() }

var (
	styleFilterBar lipgloss.Style

	styleHeader, styleFileEdit, styleFileCheckedOut, styleFileAdd, styleFileDelete, styleFileOther lipgloss.Style
	styleDir, styleMarked, styleCursor, styleFocusBorder, styleBlurBorder                          lipgloss.Style

	styleBrowserDir, styleBrowserWsFile, styleBrowserDepotFile, styleBrowserLoading lipgloss.Style
	styleOpenMe, styleOpenOther, styleOpenBoth, styleBrowserUntracked               lipgloss.Style

	styleDiffAdd, styleDiffDel, styleDiffCtx, styleDiffHdr, styleDiffHunk lipgloss.Style

	styleShelvedCL, styleShelvedFile, styleShelvedAct      lipgloss.Style
	styleCmdLogCmd, styleCmdLogOut                         lipgloss.Style
	styleConflict, styleResolved                           lipgloss.Style
	styleStreamCurrent, styleStreamNormal, styleStreamTree lipgloss.Style

	styleStatusPending, styleStatusArrow, styleStatusName lipgloss.Style
	styleStatusStream, styleStatusOffline                 lipgloss.Style
)

// letterStyle colors an action letter: M edit, A add, D delete, U needs resolve.
func letterStyle(letter string) lipgloss.Style {
	switch letter {
	case "M":
		return styleFileEdit
	case "A":
		return styleFileAdd
	case "D":
		return styleFileDelete
	case "U":
		return styleConflict
	}
	return fg(theme.Info)
}

func fg(c color.Color) lipgloss.Style { return lipgloss.NewStyle().Foreground(c) }

func buildStyles() {
	p := theme

	styleFilterBar = fg(p.Filter)

	styleHeader = fg(p.Secondary).Bold(true)
	styleFileEdit = fg(p.Edit)
	styleFileCheckedOut = lipgloss.NewStyle()
	styleFileAdd = fg(p.Add)
	styleFileDelete = fg(p.Delete)
	styleFileOther = lipgloss.NewStyle()
	// Like lazygit, names keep the default color and only status letters are colored.
	styleDir = lipgloss.NewStyle()
	styleMarked = fg(p.Marked).Bold(true)
	styleCursor = lipgloss.NewStyle().Background(p.CursorBg).Bold(true)
	styleFocusBorder = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(p.Accent)
	styleBlurBorder = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(p.Border)

	styleBrowserDir = lipgloss.NewStyle()
	styleBrowserWsFile = lipgloss.NewStyle()
	styleBrowserDepotFile = fg(p.Accent)
	styleBrowserLoading = lipgloss.NewStyle().Faint(true)
	styleOpenMe = fg(p.Add)
	styleOpenOther = fg(p.Accent)
	styleOpenBoth = fg(p.Edit)
	styleBrowserUntracked = lipgloss.NewStyle().Faint(true)

	styleDiffAdd = fg(p.Add)
	styleDiffDel = fg(p.Delete)
	styleDiffCtx = lipgloss.NewStyle()
	styleDiffHdr = lipgloss.NewStyle().Bold(true)
	styleDiffHunk = fg(p.Info)

	styleShelvedCL = fg(p.Secondary).Bold(true)
	styleShelvedFile = lipgloss.NewStyle()
	styleShelvedAct = lipgloss.NewStyle()
	styleCmdLogCmd = fg(p.Edit)
	styleCmdLogOut = lipgloss.NewStyle()
	styleConflict = fg(p.Conflict).Bold(true)
	styleResolved = lipgloss.NewStyle().Faint(true)
	styleStreamCurrent = fg(p.Add)
	styleStreamNormal = lipgloss.NewStyle()
	styleStreamTree = lipgloss.NewStyle().Faint(true)

	styleStatusPending = fg(p.Edit)
	styleStatusArrow = lipgloss.NewStyle()
	styleStatusName = lipgloss.NewStyle()
	styleStatusStream = fg(p.Add)
	styleStatusOffline = fg(p.Delete).Bold(true)
}
