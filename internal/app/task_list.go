package app

import (
	"github.com/Gaurav-Gosain/tuios/internal/config"
	"github.com/Gaurav-Gosain/tuios/internal/terminal"
)

// taskListFallbackName labels a window that has not been given a title.
const taskListFallbackName = "Terminal"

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
