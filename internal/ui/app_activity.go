package ui

import (
	"time"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
)

// activityDelay keeps quick background work, such as loading a diff, from
// flashing an indicator that shifts the hotkey bar.
const activityDelay = 300 * time.Millisecond

type activity struct {
	label   string
	started time.Time
}

type activityState struct {
	spinner spinner.Model
	pending map[uint64]activity
	nextID  uint64
	ticking bool
}

func newActivityState() activityState {
	return activityState{
		spinner: spinner.New(spinner.WithSpinner(spinner.Spinner{
			Frames: []string{"●∙∙", "∙●∙", "∙∙●", "∙●∙"},
			FPS:    180 * time.Millisecond,
		})),
		pending: make(map[uint64]activity),
	}
}

type activityDoneMsg struct {
	id  uint64
	msg tea.Msg
}

func (a *App) withActivity(label string, cmd tea.Cmd) tea.Cmd {
	if cmd == nil {
		return nil
	}
	a.activity.nextID++
	id := a.activity.nextID
	a.activity.pending[id] = activity{label: label, started: time.Now()}
	return func() tea.Msg {
		return activityDoneMsg{id: id, msg: cmd()}
	}
}

func (a *App) updateActivity(msg tea.Msg) (tea.Msg, tea.Cmd, bool) {
	switch m := msg.(type) {
	case activityDoneMsg:
		delete(a.activity.pending, m.id)
		return m.msg, nil, false
	case spinner.TickMsg:
		if m.ID > 0 && m.ID != a.activity.spinner.ID() {
			return nil, nil, true
		}
		if !a.opRunning && len(a.activity.pending) == 0 {
			a.activity.ticking = false
			return nil, nil, true
		}
		var cmd tea.Cmd
		a.activity.spinner, cmd = a.activity.spinner.Update(m)
		return nil, cmd, true
	}
	return msg, nil, false
}

func (a *App) cmdActivityTick() tea.Cmd {
	if a.activity.ticking || !a.opRunning && len(a.activity.pending) == 0 {
		return nil
	}
	a.activity.ticking = true
	return a.activity.spinner.Tick
}

func (a *App) activityLabel() string {
	if a.opRunning {
		return a.opName
	}
	var latest uint64
	for id := range a.activity.pending {
		if id > latest {
			latest = id
		}
	}
	return a.activity.pending[latest].label
}

// visibleActivity is the label to show: a guarded operation at once, background
// work only when it is taking a while. The spinner tick redraws once it is due.
func (a *App) visibleActivity(include func(label string) bool) string {
	if a.opRunning && include(a.opName) {
		return a.opName
	}
	var latest uint64
	label := ""
	for id, pending := range a.activity.pending {
		if id > latest && time.Since(pending.started) >= activityDelay && include(pending.label) {
			latest, label = id, pending.label
		}
	}
	return label
}

func (a *App) activityView() string {
	label := a.visibleActivity(func(string) bool { return true })
	if label == "" {
		return ""
	}
	return styleActivity.Render(label + " " + a.activity.spinner.View())
}

func (a *App) streamActivityView() string {
	streamAction := func(label string) bool {
		switch label {
		case "Fetching", "Syncing", "Force syncing", "Checking out", "Switching stream", "Pulling", "Promoting", "Integrating", "Preparing submit", "Submitting":
			return true
		}
		return false
	}
	label := a.visibleActivity(streamAction)
	if label == "" {
		return ""
	}
	return label + " " + a.activity.spinner.View()
}
