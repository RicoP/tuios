package app

import (
	"testing"
)

func roundTrip(t *testing.T, r *rig) {
	t.Helper()
	home := r.m.SessionName
	if err := r.m.SwitchToSession(home + "-elsewhere"); err != nil {
		t.Fatalf("switch away: %v", err)
	}
	if err := r.m.SwitchToSession(home); err != nil {
		t.Fatalf("switch back: %v", err)
	}
	if r.m.SessionName != home {
		t.Fatalf("the round trip ended on %q, want %q", r.m.SessionName, home)
	}
}
