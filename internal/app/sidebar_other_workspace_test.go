package app

import (
	"image/color"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/Gaurav-Gosain/tuios/internal/sessiontree"
)

func fgSeq(c color.Color) string {
	rendered := lipgloss.NewStyle().Foreground(c).Render("x")
	return rendered[:strings.Index(rendered, "x")]
}

// TestUnknownWorkspaceTagsNothing: a pane whose workspace is not known, and a
// session whose current workspace is not known, must both go untagged. An older
// daemon sends neither field, and a rail that tagged every row on that listing
// would be confidently wrong about all of them.
func TestUnknownWorkspaceTagsNothing(t *testing.T) {
	m, _ := sectionsTestOS(t, 120, 30)
	tree := sessiontree.Build([]sessiontree.SessionInput{
		{Name: "api", Windows: []sessiontree.WindowInput{
			{ID: "dddddddd4444", Title: "server"},
			{ID: "eeeeeeee5555", Title: "worker"},
		}},
	})
	for _, e := range m.sidebarTerminals(tree.Sessions, "api") {
		if e.Tag != "" {
			t.Errorf("pane %q was tagged %q off a listing that says nothing about workspaces", e.WindowID, e.Tag)
		}
	}
}

func TestZeroBasedWorkspaceLabels(t *testing.T) {
	m, _ := sectionsTestOS(t, 120, 30)
	m.Settings.WorkspaceIndexOffset = 1
	tree := sessiontree.Build([]sessiontree.SessionInput{
		{Name: "api", CurrentWorkspace: 1, Windows: []sessiontree.WindowInput{
			{ID: "aaaaaaaa1111", Title: "worker", Workspace: 2},
		}},
	})
	if tag := m.sidebarTerminals(tree.Sessions, "api")[0].Tag; tag != "w1" {
		t.Errorf("other session's workspace tag = %q, want w1", tag)
	}
	m.BeginRenameWorkspace(1)
	if title := m.RenameDialogTitle(); title != "Rename workspace 0" {
		t.Errorf("rename dialog title = %q, want Rename workspace 0", title)
	}
	for _, item := range m.sidebarSessionSettingItems() {
		if item.Label != "Left workspaces" {
			continue
		}
		item.adjust(m, 1)
		if got := item.value(m); got != "0" || item.Options[1] != "0" {
			t.Errorf("first workspace displays as %q (option %q), want 0", got, item.Options[1])
		}
		if slot := m.sidebarSessionConfig(sidebarLeft).SessionWorkspace; slot != 1 {
			t.Errorf("saved workspace slot = %d, want 1", slot)
		}
		return
	}
	t.Fatal("missing left workspace setting")
}
