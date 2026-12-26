package app

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/Gaurav-Gosain/tuios/internal/terminal"
)

func paneAt(m *OS, x, y int) int {
	for i, w := range m.Windows {
		if x >= w.X && x < w.X+w.Width && y >= w.Y && y < w.Y+w.Height {
			return i
		}
	}
	return -1
}

func wantGap(_ string, shared bool, gap int) int {
	if shared {
		return max(gap, 1)
	}
	return gap
}

func checkLayoutContract(t *testing.T, m *OS, label, mode string, shared bool, gap int) {
	t.Helper()
	want := wantGap(mode, shared, gap)
	bounds := usableForTest(m)

	for i, w := range m.Windows {
		if w.Width <= 0 || w.Height <= 0 {
			t.Errorf("%s: pane %d is %dx%d", label, i, w.Width, w.Height)
		}
		if mode != LayoutModeScrolling {
			if w.X < bounds.X || w.X+w.Width > bounds.X+bounds.W {
				t.Errorf("%s: pane %d spans columns %d..%d, outside the region %d..%d",
					label, i, w.X, w.X+w.Width, bounds.X, bounds.X+bounds.W)
			}
		}
		if w.Y < bounds.Y || w.Y+w.Height > bounds.Y+bounds.H {
			t.Errorf("%s: pane %d spans rows %d..%d, outside the region %d..%d",
				label, i, w.Y, w.Y+w.Height, bounds.Y, bounds.Y+bounds.H)
		}
	}

	for a := 0; a < len(m.Windows); a++ {
		for b := a + 1; b < len(m.Windows); b++ {
			wa, wb := m.Windows[a], m.Windows[b]
			if wa.X < wb.X+wb.Width && wb.X < wa.X+wa.Width &&
				wa.Y < wb.Y+wb.Height && wb.Y < wa.Y+wa.Height {
				t.Errorf("%s: panes %d (%d,%d %dx%d) and %d (%d,%d %dx%d) overlap",
					label, a, wa.X, wa.Y, wa.Width, wa.Height, b, wb.X, wb.Y, wb.Width, wb.Height)
			}
		}
	}

	for i, a := range m.Windows {
		for y := a.Y; y < a.Y+a.Height; y++ {
			for x := a.X + a.Width; x < bounds.X+bounds.W; x++ {
				if j := paneAt(m, x, y); j >= 0 {
					if d := x - (a.X + a.Width); d != want {
						t.Errorf("%s: %d cells between pane %d and pane %d on row %d, want %d",
							label, d, i, j, y, want)
					}
					break
				}
			}
		}
		for x := a.X; x < a.X+a.Width; x++ {
			for y := a.Y + a.Height; y < bounds.Y+bounds.H; y++ {
				if j := paneAt(m, x, y); j >= 0 {
					if d := y - (a.Y + a.Height); d != want {
						t.Errorf("%s: %d cells between pane %d and pane %d on column %d, want %d",
							label, d, i, j, x, want)
					}
					break
				}
			}
		}
	}
}

var contractSizes = []struct{ w, h int }{{160, 48}, {120, 40}, {80, 24}, {51, 37}, {61, 20}, {45, 14}}

func contractCounts(mode string) []int {
	if mode == LayoutModeBSP {
		return []int{1, 2, 3, 4, 5, 6}
	}
	return []int{1, 2, 3, 4, 5, 6, 7, 9}
}

func fillGuest(w *terminal.Window, mark rune) {
	w.LockIO()
	_, _ = w.Terminal.Write([]byte(strings.Repeat(string(mark), w.ContentWidth())))
	w.UnlockIO()
	w.MarkContentDirty()
}

func frameRows(m *OS) [][]rune {
	lines := strings.Split(lipgloss.Sprint(m.GetCanvas(true).Render()), "\n")
	rows := make([][]rune, len(lines))
	for i, line := range lines {
		rows[i] = []rune(ansi.Strip(line))
	}
	return rows
}

func isBoxDrawing(r rune) bool {
	return (r >= 0x2500 && r <= 0x257F) || r == '|' || r == '-'
}
