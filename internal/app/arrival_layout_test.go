package app

import (
	"testing"
	"time"

	"github.com/Gaurav-Gosain/tuios/internal/config"
	"github.com/Gaurav-Gosain/tuios/internal/session"
)

func arrive(t *testing.T, name string, cols, rows int, viewOnly bool) *OS {
	t.Helper()
	c := session.NewTUIClient()
	c.ViewOnly = viewOnly
	if err := c.Connect("test", cols, rows); err != nil {
		t.Fatalf("connect: %v", err)
	}
	state, err := c.AttachSession(name, false, cols, rows)
	if err != nil {
		t.Fatalf("attach: %v", err)
	}
	t.Cleanup(func() { _ = c.Close() })
	cfg := config.DefaultConfig()
	m := NewOS(OSOptions{
		UserConfig:      cfg,
		KeybindRegistry: config.NewKeybindRegistry(cfg),
		IsDaemonSession: true,
		DaemonClient:    c,
		SessionName:     c.SessionName(),
	})
	t.Cleanup(m.Cleanup)
	m.WireDaemonClient(c)
	c.StartReadLoop()
	m.RestoreAttachedSession(state)
	drainExits(t, m)
	return m
}

func noMotion(t *testing.T) {
	t.Helper()
	prev := config.Global.Motion
	config.Global.Motion = config.MotionNone
	t.Cleanup(func() { config.Global.Motion = prev })
}

func (m *OS) handlePending(within time.Duration) int {
	n := 0
	for {
		select {
		case ev := <-m.ClientEventChan:
			m.Update(clientEventMsg(ev))
			n++
		case <-time.After(within):
			return n
		}
	}
}

func shiftPane(r *rig) {
	w := r.win(1)
	w.X, w.Y = r.win(0).X, r.win(0).Y
	w.Resize(r.m.PaneWidth(), r.m.PaneHeight())
	r.m.SyncStateToDaemon()
}

type sentState struct {
	*session.SessionState
	byClient bool
}

func watchStates(t *testing.T, name string) <-chan sentState {
	t.Helper()
	states := make(chan sentState, 256)
	c := joinClient(t, name, holderCols, holderRows)
	c.OnStateSync(func(st *session.SessionState, _, source string) {
		states <- sentState{st, source != ""}
	})
	return states
}

func nextNamed(t *testing.T, states <-chan sentState, name string) (before []*session.SessionState) {
	t.Helper()
	deadline := time.After(rigWait)
	for {
		select {
		case st := <-states:
			for _, w := range st.Windows {
				if w.CustomName == name {
					return before
				}
			}
			if st.byClient {
				before = append(before, st.SessionState)
			}
		case <-deadline:
			t.Fatalf("no state with the pane name %q arrived", name)
		}
	}
}

func pushAndWait(t *testing.T, r *rig, states <-chan sentState) {
	t.Helper()
	r.win(0).CustomName = "ready"
	r.m.SyncStateToDaemon()
	nextNamed(t, states, "ready")
}
