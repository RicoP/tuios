package app

import (
	"slices"
	"strings"
	"testing"

	"github.com/Gaurav-Gosain/tuios/internal/config"
	"github.com/Gaurav-Gosain/tuios/internal/terminal"
)

func taskListOS(t *testing.T) *OS {
	t.Helper()
	a, b := newTestWindow(t, "alpha", 40, 12), newTestWindow(t, "bravo", 40, 12)
	a.CustomName, b.CustomName = "alpha", "bravo"
	other := newTestWindow(t, "other", 40, 12)
	m := newTestOS(a)
	m.Windows = []*terminal.Window{a, b, other}
	for _, w := range m.Windows {
		w.Workspace = 1
	}
	other.Workspace, other.CustomName = 2, "elsewhere"
	m.CurrentWorkspace, m.FocusedWindow = 1, 0
	m.Width, m.Height = 120, 30
	m.UserConfig = config.DefaultConfig()
	return m
}

func TestTaskListShowsEveryWindowOfTheDesktop(t *testing.T) {
	m := taskListOS(t)
	m.Windows[1].Minimized = true
	if got := m.TaskListWindows(); !slices.Equal(got, []int{0, 1}) {
		t.Fatalf("task list = %v, want the open and the minimized window of this desktop", got)
	}
	row := dockRow(t, m)
	if !strings.Contains(row, " alpha ") || !strings.Contains(row, " bravo ") || strings.Contains(row, "elsewhere") {
		t.Fatalf("dock row = %q", row)
	}
}

func TestTaskListClickRaisesMinimizesAndRestores(t *testing.T) {
	m := taskListOS(t)

	m.ActivateTaskListWindow(1)
	if m.FocusedWindow != 1 || m.Mode != TerminalMode {
		t.Fatalf("first click: focused %d, mode %v; want window 1 taking keys", m.FocusedWindow, m.Mode)
	}
	m.ActivateTaskListWindow(1)
	if !m.Windows[1].Minimized {
		t.Fatal("a click on the focused entry did not minimize it")
	}
	m.ActivateTaskListWindow(1)
	if m.Windows[1].Minimized || m.FocusedWindow != 1 || m.Mode != TerminalMode {
		t.Fatalf("restore: minimized %v, focused %d, mode %v", m.Windows[1].Minimized, m.FocusedWindow, m.Mode)
	}
}

func TestDefaultDockReadsStartListDesktopsClock(t *testing.T) {
	m := taskListOS(t)
	m.Settings.DockbarPosition = config.DefaultDockbarPosition
	m.Settings.ShowClock, m.Settings.HideClock = true, false
	row := dockRow(t, m)

	close := strings.Index(row, dockSessionIcon(DockSessionClose, &m.Settings))
	entry := strings.Index(row, " alpha ")
	if close < 0 || entry < 0 || close > entry {
		t.Fatalf("the close control is not left of the task list: %q", row)
	}
	if len(m.dockWorkspaceHits) == 0 || m.dockWorkspaceHits[0].X0 < m.dockItemHits[len(m.dockItemHits)-1].X1 {
		t.Fatalf("the desktop list is not right of the task list: %q", row)
	}
	if config.DefaultDockbarPosition != "bottom" {
		t.Fatalf("default dock position = %q", config.DefaultDockbarPosition)
	}
}
