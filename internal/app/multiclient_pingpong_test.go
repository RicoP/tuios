package app

import (
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Gaurav-Gosain/tuios/internal/config"
	"github.com/Gaurav-Gosain/tuios/internal/session"
)

type peer struct {
	m *OS
	c *session.TUIClient
}

type exchange struct {
	t     *testing.T
	mu    sync.Mutex
	q     []func()
	n     int
	trace []string
}

const exchangeTraceMax = 64

func (e *exchange) note(format string, args ...any) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.trace = append(e.trace, fmt.Sprintf(format, args...))
	if over := len(e.trace) - exchangeTraceMax; over > 0 {
		e.trace = e.trace[over:]
	}
}

func (e *exchange) traceText() string {
	e.mu.Lock()
	defer e.mu.Unlock()
	if len(e.trace) == 0 {
		return " trace: nothing applied"
	}
	return " trace, oldest first:\n  " + strings.Join(e.trace, "\n  ")
}

func (e *exchange) enqueue(f func()) {
	e.mu.Lock()
	e.q = append(e.q, f)
	e.mu.Unlock()
}

func (e *exchange) take() (func(), bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if len(e.q) == 0 {
		return nil, false
	}
	f := e.q[0]
	e.q = e.q[1:]
	return f, true
}

func (e *exchange) queued() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return len(e.q) > 0
}

func (e *exchange) route(c *session.TUIClient, m *OS, label string) {
	c.OnStateSync(func(state *session.SessionState, _, sourceID string) {
		e.enqueue(func() {
			e.n++
			if err := m.ApplyStateSyncFrom(state, sourceID); err != nil {
				e.t.Errorf("%s: apply state sync: %v", label, err)
			}
		})
	})
	c.OnSessionResize(func(width, height, clientCount int, reserve session.LayoutReserve) {
		gen := c.SessionLayoutGeneration()
		e.enqueue(func() {
			e.n++
			m.Update(SessionResizeMsg{
				Width:       width,
				Height:      height,
				ClientCount: clientCount,
				Reserve:     reserve,
				Generation:  gen,
			})
		})
	})
}

func (e *exchange) settle(limit int, quiet time.Duration) int {
	for e.n < limit {
		f, ok := e.take()
		if !ok {
			deadline := time.Now().Add(quiet)
			for time.Now().Before(deadline) {
				time.Sleep(5 * time.Millisecond)
				if f, ok = e.take(); ok {
					break
				}
			}
			if !ok {
				return e.n
			}
		}
		f()
	}
	return e.n
}

func (e *exchange) settleBox(r *rig, p *peer) {
	e.t.Helper()
	deadline := time.Now().Add(rigWait)
	for {
		e.settle(200, 50*time.Millisecond)
		local, remote := r.client.SessionLayoutReserve(), p.c.SessionLayoutReserve()
		queued := e.queued()
		if queued == false && local == remote &&
			r.m.SessionReserve == local && p.m.SessionReserve == remote {
			e.n = 0
			return
		}
		if time.Now().After(deadline) {
			e.t.Fatalf("the session never settled on one box:\n local client %+v os %+v\n peer  client %+v os %+v",
				local, r.m.SessionReserve, remote, p.m.SessionReserve)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func joinPeerOS(t *testing.T, r *rig, cols, rows int) *peer {
	t.Helper()
	m, c := attachClientOS(t, r.session, cols, rows, false)
	return &peer{m: m, c: c}
}

func rects(m *OS) string {
	out := ""
	for _, w := range m.Windows {
		if w.Workspace != m.CurrentWorkspace || w.Minimized || w.IsFloating {
			continue
		}
		out += fmt.Sprintf("%s@%d,%d %dx%d ", shortID(w.PTYID), w.X, w.Y, w.Width, w.Height)
	}
	return out
}

func contentSizes(m *OS) string {
	out := ""
	for _, w := range m.Windows {
		out += fmt.Sprintf("%s=%dx%d ", shortID(w.PTYID), w.ContentWidth(), w.ContentHeight())
	}
	return out
}

func twoClientsMidSizeChange(t *testing.T) (*rig, *peer, *exchange) {
	t.Helper()
	prevAnim := config.Global.Motion
	config.Global.Motion = config.MotionNone
	t.Cleanup(func() { config.Global.Motion = prevAnim })

	r := newRigSized(t, 2, holderCols, holderRows)
	r.tile()
	ex := &exchange{t: t}
	r.m.SyncStateToDaemon()
	ex.route(r.client, r.m, "local")
	ex.settle(10, 200*time.Millisecond)
	p := joinPeerOS(t, r, holderCols, holderRows)

	p.m.EffectiveWidth = holderCols - 24
	tileForTest(p.m)

	ex.route(p.c, p.m, "peer")
	ex.n = 0
	return r, p, ex
}
