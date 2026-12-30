package app

import (
	"hash/maphash"
	"math"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/Gaurav-Gosain/tuios/internal/layout"
	"github.com/Gaurav-Gosain/tuios/internal/terminal"
)

var snapSeed = maphash.MakeSeed()

const pivotRest = 300 * time.Millisecond

type pivotDrag struct {
	active bool
	gen    int
	x, y   int
	from   layout.Pivot
}

// PivotRestedMsg ends a pivot move once the pointer has rested.
type PivotRestedMsg struct{ Gen int }

func (m *OS) zonesInUse(workspace int) (used layout.SnapSet) {
	for _, w := range m.Windows {
		if w != nil && w.Workspace == workspace && w.Snapped() && !w.Minimized {
			used = used.With(layout.Snap(w.SnapZone))
		}
	}
	return used
}

func (m *OS) zoneRect(workspace int, zone SnapQuarter) layout.Rect {
	r := layout.SnapRect(m.snapRegion(), m.WorkspacePivots[workspace], m.zonesInUse(workspace), zone)
	r.W, r.H = max(r.W, layout.SnapMinWidth), max(r.H, layout.SnapMinHeight)
	return r
}

func (m *OS) snapLayoutHash() uint64 {
	var h maphash.Hash
	h.SetSeed(snapSeed)
	maphash.WriteComparable(&h, m.snapRegion())
	for _, w := range m.Windows {
		if w == nil || !w.Snapped() {
			continue
		}
		maphash.WriteComparable(&h, w.ID)
		maphash.WriteComparable(&h, [2]int{w.Workspace, w.SnapZone})
		maphash.WriteComparable(&h, w.Minimized)
		maphash.WriteComparable(&h, m.WorkspacePivots[w.Workspace])
	}
	return h.Sum64()
}

func (m *OS) inSnapGroup(w, of *terminal.Window) bool {
	return of != nil && of.Snapped() && w.Snapped() && w.Workspace == of.Workspace
}

// MovePivot moves the pivot of the current workspace with the pointer at
// (x, y), from where the move began. The move ends when the pointer rests,
// which the returned command reports.
func (m *OS) MovePivot(x, y int) tea.Cmd {
	if !m.pivotDrag.active {
		m.pivotDrag = pivotDrag{active: true, gen: m.pivotDrag.gen, x: x, y: y, from: m.WorkspacePivots[m.CurrentWorkspace]}
		m.holdGestureAnnouncements()
	}
	m.BreakAltTaps()
	m.pivotDrag.gen++
	gen := m.pivotDrag.gen

	region := m.snapRegion()
	pivot := layout.Pivot{
		DX: m.pivotDrag.from.DX + float64(x-m.pivotDrag.x)/float64(max(region.W, 1)),
		DY: m.pivotDrag.from.DY + float64(y-m.pivotDrag.y)/float64(max(region.H, 1)),
	}.Clamp(region)
	pivot.DX, pivot.DY = round4(pivot.DX), round4(pivot.DY)
	if m.WorkspacePivots == nil {
		m.WorkspacePivots = map[int]layout.Pivot{}
	}
	m.WorkspacePivots[m.CurrentWorkspace] = pivot

	return tea.Tick(pivotRest, func(time.Time) tea.Msg { return PivotRestedMsg{Gen: gen} })
}

// TapAlt notes a press of Alt on its own at now. The second of two in a row
// puts the pivot of the current workspace back in the middle.
func (m *OS) TapAlt(now time.Time) {
	if m.altTapped.IsZero() || now.Sub(m.altTapped) > m.DoubleClickWindow() {
		m.altTapped = now
		return
	}
	m.altTapped = time.Time{}
	m.EndPivotMove()
	if _, moved := m.WorkspacePivots[m.CurrentWorkspace]; moved {
		m.WorkspacePivots[m.CurrentWorkspace] = layout.Pivot{}
		m.SyncStateToDaemon()
	}
}

// BreakAltTaps notes input between two presses of Alt, which are then not in
// a row.
func (m *OS) BreakAltTaps() { m.altTapped = time.Time{} }

// PivotMoving reports whether the pointer is moving the pivot.
func (m *OS) PivotMoving() bool { return m.pivotDrag.active }

// HasSnappedWindows reports whether the current workspace shows a snapped
// window, which is what a pivot moves.
func (m *OS) HasSnappedWindows() bool { return m.zonesInUse(m.CurrentWorkspace) != 0 }

func round4(f float64) float64 { return math.Round(f*10000) / 10000 }

// EndPivotMove ends the pivot move, tells the programs their sizes and records
// where the pivot was left.
func (m *OS) EndPivotMove() {
	if !m.pivotDrag.active {
		return
	}
	m.pivotDrag = pivotDrag{gen: m.pivotDrag.gen}
	m.releaseGestureAnnouncements()
	m.SyncStateToDaemon()
}
