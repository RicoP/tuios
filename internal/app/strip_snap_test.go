package app

import (
	"testing"

	uv "github.com/charmbracelet/ultraviolet"
)

// TestStripTouchReport is the decoding of tuios-web's finger report, and the
// sequences that only look like it.
func TestStripTouchReport(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want StripTouchMsg
		ok   bool
	}{
		{"\x1b[7503;2;50;15;3~", StripTouchMsg{Kind: StripTouchRight, X: 49, Y: 14, Cells: 3}, true},
		{"\x1b[7503;1;1;1~", StripTouchMsg{Kind: StripTouchLeft, X: 0, Y: 0, Cells: 1}, true},
		{"\x1b[7503;3;10;4~", StripTouchMsg{Kind: StripTouchLift, X: 9, Y: 3, Cells: 1}, true},
		{"\x1b[7503;2;5;5;99999~", StripTouchMsg{Kind: StripTouchRight, X: 4, Y: 4, Cells: stripTouchMaxCells}, true},
		{"\x1b[7503;4;5;5~", StripTouchMsg{}, false},
		{"\x1b[7503;2;5~", StripTouchMsg{}, false},
		{"\x1b[7503;2;5;5;1;1~", StripTouchMsg{}, false},
		{"\x1b[7503;2;-5;5~", StripTouchMsg{}, false},
		{"\x1b[7504;2;5;5~", StripTouchMsg{}, false},
	} {
		got := stripTouchReport(uv.UnknownCsiEvent(tc.in))
		msg, ok := got.(StripTouchMsg)
		if ok != tc.ok || (ok && msg != tc.want) {
			t.Errorf("%q: got %#v, want %#v (a report: %v)", tc.in, got, tc.want, tc.ok)
		}
	}
}
