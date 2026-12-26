package app

import (
	"testing"

	"github.com/Gaurav-Gosain/tuios/internal/session"
)

// TestUnstatedLayoutModeLeavesTheClientAlone is what makes the field additive.
// State written before it existed, and any client that does not set it, must not
// reset this client's layout to a default nobody chose.
func TestUnstatedLayoutModeLeavesTheClientAlone(t *testing.T) {
	m := NewOS(OSOptions{})
	m.Width, m.Height = 100, 40
	m.UseScrollingLayout, m.UseBSPLayout = true, false

	m.ApplyStateSync(&session.SessionState{Name: "s", CurrentWorkspace: 1, AutoTiling: true})

	if !m.UseScrollingLayout {
		t.Fatal("a sync with no layout_mode reset the client's layout mode")
	}
}
