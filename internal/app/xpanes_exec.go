package app

import (
	"github.com/Gaurav-Gosain/tuios/internal/errfmt"
	"github.com/Gaurav-Gosain/tuios/internal/terminal"
)

// ErrNotHereYet is in the error for a window, or a workspace switch, this
// client has not heard of yet. tuios xpanes matches it to retry.
const ErrNotHereYet = "is not in this client yet"

func (m *OS) lookUpWindows(targets []string) ([]*terminal.Window, error) {
	out := make([]*terminal.Window, 0, len(targets))
	for _, t := range targets {
		id, err := m.resolveWindowTarget(t)
		if err != nil {
			return nil, errfmt.Errorf("window %s %s: %w", t, ErrNotHereYet, err)
		}
		w := m.windowByID(id)
		switch {
		case w == nil:
			return nil, errfmt.Errorf("window %s %s", t, ErrNotHereYet)
		case w.Workspace != m.CurrentWorkspace:
			return nil, errfmt.Errorf("window %s is on workspace %d, and workspace %d is showing. The window %s on the showing workspace", t, w.Workspace, m.CurrentWorkspace, ErrNotHereYet)
		case w.Minimized:
			return nil, errfmt.Errorf("window %s is minimized", t)
		}
		out = append(out, w)
	}
	return out, nil
}

// ArrangePanesExec lays out the tiled panes of a workspace again as tiled,
// even-horizontal or even-vertical. args is [workspace [window...]]. The
// workspace must be the one showing, so a person who switched away is not
// given a new layout on the workspace they switched to. The named windows
// come first, in the order given, and the other panes of the workspace follow
// in window order. The workspace's split ratios are replaced.
func (m *OS) ArrangePanesExec(kind string, args []string) error {
	return errNoTiling
}

// SetMultifocusExec makes the multifocus set exactly the named windows. Each
// must be on the showing workspace and not minimized. With none it clears the
// set. A popup cannot join, as with the toggle.
func (m *OS) SetMultifocusExec(windows []string) error {
	named, err := m.lookUpWindows(windows)
	if err != nil {
		return err
	}
	set := make(map[string]bool, len(named))
	for _, w := range named {
		if w.IsPopup {
			return errfmt.Errorf("window %s is a popup, and a popup cannot join multifocus", w.ID)
		}
		set[w.ID] = true
	}
	for _, w := range m.Windows {
		if m.MultifocusSet[w.ID] || set[w.ID] {
			w.InvalidateCache()
		}
	}
	if len(set) == 0 {
		m.MultifocusSet = nil
		m.ShowNotification("Multifocus: cleared", "info", m.Settings.NotificationDuration)
		return nil
	}
	m.MultifocusSet = set
	m.showMultifocusCount()
	return nil
}
