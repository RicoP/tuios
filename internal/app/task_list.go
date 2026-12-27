package app

import (
	"time"

	"github.com/Gaurav-Gosain/tuios/internal/config"
	"github.com/Gaurav-Gosain/tuios/internal/terminal"
)

const taskListFallbackName = "Terminal"

// DockNewWindow names the dock's button after the task list, which opens a new
// window.
const DockNewWindow = "new-window"

func (m *OS) dockNewWindowCell() string {
	pal := m.groundUIPtr()
	return sgrFg(pal.Panel, m.Settings.GetDockPillLeftChar()) +
		sgrRun(sgrStyle{fg: pal.FgDim, bg: pal.Panel, bold: true}, " + ", "", 0, "") +
		sgrFg(pal.Panel, m.Settings.GetDockPillRightChar())
}

// TaskListWindows returns the windows the dock's task list shows: every window
// of the current workspace, minimized or not, in the order they were opened.
func (m *OS) TaskListWindows() []int {
	var out []int
	for i, w := range m.Windows {
		if w != nil && w.Workspace == m.CurrentWorkspace && !w.IsScratch && !w.IsPopup {
			out = append(out, i)
		}
	}
	return out
}

func (m *OS) taskListName(w *terminal.Window) string {
	if name := printableTitle(m.paneTabTitle(w)); name != "" {
		return name
	}
	return taskListFallbackName
}

// ActivateTaskListWindow is a click on a task list entry: it restores a
// minimized window, minimizes the focused one, and raises any other.
func (m *OS) ActivateTaskListWindow(i int) {
	if i < 0 || i >= len(m.Windows) {
		return
	}
	switch {
	case m.Windows[i].Minimized:
		m.RestoreWindow(i)
	case i == m.FocusedWindow:
		m.MinimizeWindow(i)
		return
	default:
		m.FocusWindow(i)
	}
	if m.Settings.ClickToType == config.ClickToTypeSingle {
		m.ChooseMode(TerminalMode, ModeCauseClick)
	}
}

const programNameEvery = time.Second

func (m *OS) programNamesDue(now time.Time) bool {
	return now.Sub(m.programNamesAt) >= programNameEvery && m.hasLocalPTY()
}

func (m *OS) hasLocalPTY() bool {
	for _, w := range m.Windows {
		if w != nil && !w.DaemonMode && w.Pty != nil {
			return true
		}
	}
	return false
}

func (m *OS) refreshProgramNames(now time.Time) (changed bool) {
	if !m.programNamesDue(now) {
		return false
	}
	m.programNamesAt = now
	for _, w := range m.Windows {
		if w != nil && w.RefreshProgramName() {
			w.InvalidateCache()
			changed = true
		}
	}
	if changed {
		m.MarkAllDirty()
	}
	return changed
}
