package app

import (
	"testing"
	"time"

	"github.com/Gaurav-Gosain/tuios/internal/config"
	"github.com/Gaurav-Gosain/tuios/internal/session"
)

type clientGlobals struct {
	shared bool
	gap    int
}

func (g clientGlobals) install() {
	config.Global.SharedBorders = g.shared
	config.Global.PaneGap = g.gap
}

func routeSide(ex *exchange, c *session.TUIClient, m *OS, label string, g clientGlobals) {
	c.OnStateSync(func(state *session.SessionState, _, sourceID string) {
		ex.enqueue(func() {
			ex.n++
			g.install()
			stale := c.PredatesOwnPush(state)
			if err := m.ApplyStateSyncFrom(state, sourceID); err != nil {
				ex.t.Errorf("%s: apply state sync: %v", label, err)
			}
			ex.note("%s state from %s: v=%d snap=%d pushes seen=%d tiling=%v predates own push=%v, now tiling=%v %s",
				label, sourceName(sourceID), state.Version, state.SnapshotSeq, len(state.PushSeen), state.AutoTiling, stale, m.AutoTiling, rects(m))
		})
	})
	c.OnSessionResize(func(width, height, clientCount int, reserve session.LayoutReserve) {
		gen := c.SessionLayoutGeneration()
		ex.enqueue(func() {
			ex.n++
			g.install()
			m.Update(SessionResizeMsg{
				Width:       width,
				Height:      height,
				ClientCount: clientCount,
				Reserve:     reserve,
				Generation:  gen,
			})
			ex.note("%s resize %dx%d gen=%d clients=%d, now tiling=%v %s", label, width, height, gen, clientCount, m.AutoTiling, rects(m))
		})
	})
}

func sourceName(sourceID string) string {
	if sourceID == "" {
		return "the daemon"
	}
	return "a peer"
}

func settleUntil(t *testing.T, ex *exchange, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(rigWait)
	for {
		ex.settle(400, 50*time.Millisecond)
		if cond() {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s\n%s", what, ex.traceText())
		}
		time.Sleep(10 * time.Millisecond)
	}
}
