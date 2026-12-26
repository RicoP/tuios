package app_test

import (
	"maps"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/Gaurav-Gosain/tuios/internal/apptest"
	"github.com/Gaurav-Gosain/tuios/internal/session"
)

func windowRects(f *apptest.Fixture) map[string][4]int {
	out := map[string][4]int{}
	for _, w := range f.M.Windows {
		if w.Workspace == f.M.CurrentWorkspace {
			out[w.Title()] = [4]int{w.X, w.Y, w.Width, w.Height}
		}
	}
	return out
}

func paneWorkspace(t *testing.T, f *apptest.Fixture, title string) int {
	t.Helper()
	for _, w := range f.M.Windows {
		if w.Title() == title {
			return w.Workspace
		}
	}
	t.Fatalf("no pane titled %q", title)
	return 0
}

// TestMoveWorkspaceBySwapsAndFollows: moving workspace 1 right swaps it with
// workspace 2 and the view follows. Its windows, their places and its name go
// to workspace 2, and workspace 2's come to 1. Moving the first workspace left
// changes nothing.
// Negative control: renumber nothing in renumberLocalWorkspaces.
func TestMoveWorkspaceBySwapsAndFollows(t *testing.T) {
	f := apptest.New(t, apptest.Workspaces(map[int]int{1: 3, 2: 1}))
	f.Push(func(s *session.SessionState) { s.WorkspaceNames = map[int]string{1: "code", 2: "logs"} })
	if f.M.WorkspaceNames[1] != "code" {
		t.Fatalf("the pushed workspace names did not arrive: %v", f.M.WorkspaceNames)
	}
	start := windowRects(f)
	for range 4 {
		f.Action("resize_master_grow")
	}
	before := windowRects(f)
	if maps.Equal(before, start) {
		t.Fatal("widening the split changed no pane; the layout check would prove nothing")
	}

	f.Action("move_workspace_right")

	if f.M.CurrentWorkspace != 2 {
		t.Errorf("the view is on workspace %d, want 2", f.M.CurrentWorkspace)
	}
	for title, want := range map[string]int{"pane 1": 2, "pane 2": 2, "pane 3": 2, "pane 4": 1} {
		if got := paneWorkspace(t, f, title); got != want {
			t.Errorf("%s is on workspace %d, want %d", title, got, want)
		}
	}
	if f.M.WorkspaceNames[2] != "code" || f.M.WorkspaceNames[1] != "logs" {
		t.Errorf("names are %v, want the two swapped", f.M.WorkspaceNames)
	}
	f.Send(tea.WindowSizeMsg{Width: 100, Height: 40})
	f.Send(tea.WindowSizeMsg{Width: 120, Height: 40})
	if after := windowRects(f); !maps.Equal(after, before) {
		t.Errorf("workspace 1's layout did not move with its panes:\nbefore %v\nafter  %v", before, after)
	}

	f.Action("switch_workspace_1")
	only := windowRects(f)
	f.Action("move_workspace_left")
	if f.M.CurrentWorkspace != 1 || paneWorkspace(t, f, "pane 4") != 1 || !maps.Equal(windowRects(f), only) {
		t.Error("moving the first workspace left changed something")
	}
}
