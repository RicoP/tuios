package guibridge

import (
	"errors"

	"github.com/Gaurav-Gosain/tuios/internal/app"
	"github.com/Gaurav-Gosain/tuios/internal/errfmt"
	"github.com/Gaurav-Gosain/tuios/internal/layout"
)

// Rect is a box in cells.
type Rect struct {
	X int `json:"x"`
	Y int `json:"y"`
	W int `json:"w"`
	H int `json:"h"`
}

func rectOf(r layout.Rect) Rect { return Rect{X: r.X, Y: r.Y, W: r.W, H: r.H} }

// Tree is one workspace's split tree.
type Tree struct {
	// Bounds is the box the tree is laid out in, and Gap the cells kept
	// between two neighbouring panes. Rect on every node follows from them.
	Bounds Rect `json:"bounds"`
	Gap    int  `json:"gap"`
	// Scheme is where the tiler puts the next new pane: spiral,
	// longest_side, alternate or smart_split.
	Scheme string `json:"scheme"`
	Root   *Node  `json:"root"`
}

// Node is a split or a pane in a Tree.
type Node struct {
	// ID names the node while the tree holds it. A split keeps its ID across
	// every edit that keeps the split, so set-ratio names a split by it. A
	// tree that another client replaces comes back with new IDs.
	ID uint64 `json:"id"`
	// Window is set on a leaf: the pane's window ID.
	Window string `json:"window,omitempty"`
	// Axis is set on a split: "x" puts A left of B, "y" puts A above B.
	Axis string `json:"axis,omitempty"`
	// Ratio is the share of the split's box that A takes, 0 to 1.
	Ratio float64 `json:"ratio,omitempty"`
	// Rect is the node's box, in cells.
	Rect Rect  `json:"rect"`
	A    *Node `json:"a,omitempty"`
	B    *Node `json:"b,omitempty"`
}

func runLayout(o *app.OS, c Command) (*Result, error) {
	switch c.Op {
	case "float-geometry":
		if c.ID == "" || c.Rect == nil {
			return nil, errors.New("float-geometry needs id and rect")
		}
		return nil, o.SetFloatingGeometry(c.ID, c.Rect.X, c.Rect.Y, c.Rect.W, c.Rect.H)
	case "":
		return nil, errors.New("layout needs op")
	}
	return nil, errfmt.Errorf("layout op %q is not known", c.Op)
}
