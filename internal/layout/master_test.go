package layout

import (
	"fmt"
	"testing"
)

func legacyMasterStack(n, screenWidth, usableHeight, topMargin int, masterRatio, stackRatio float64, gap int) []TileLayout {
	if n == 0 {
		return nil
	}
	layouts := make([]TileLayout, 0, n)
	if masterRatio <= 0 {
		masterRatio = float64(MasterRatioDefault) / 100
	}
	masterRatio = clampSplitRatio(masterRatio)
	switch n {
	case 1:
		layouts = append(layouts, TileLayout{X: 0, Y: topMargin, Width: screenWidth, Height: usableHeight})
	case 2:
		if screenWidth >= usableHeight*cellAspect {
			near, far := splitByRatio(0, screenWidth, masterRatio, gap)
			layouts = append(layouts,
				TileLayout{X: near.Pos, Y: topMargin, Width: near.Size, Height: usableHeight},
				TileLayout{X: far.Pos, Y: topMargin, Width: far.Size, Height: usableHeight},
			)
			break
		}
		near, far := splitByRatio(topMargin, usableHeight, masterRatio, gap)
		layouts = append(layouts,
			TileLayout{X: 0, Y: near.Pos, Width: screenWidth, Height: near.Size},
			TileLayout{X: 0, Y: far.Pos, Width: screenWidth, Height: far.Size},
		)
	case 3:
		master, stack := splitByRatio(0, screenWidth, masterRatio, gap)
		rows := spans(topMargin, usableHeight, 2, gap)
		if stackRatio > 0 {
			top, bottom := splitByRatio(topMargin, usableHeight, clampSplitRatio(stackRatio), gap)
			rows = []span{top, bottom}
		}
		layouts = append(layouts,
			TileLayout{X: master.Pos, Y: topMargin, Width: master.Size, Height: usableHeight},
			TileLayout{X: stack.Pos, Y: rows[0].Pos, Width: stack.Size, Height: rows[0].Size},
			TileLayout{X: stack.Pos, Y: rows[1].Pos, Width: stack.Size, Height: rows[1].Size},
		)
	default:
		cols := gridColumns(n)
		rowCount := (n + cols - 1) / cols
		rows := spans(topMargin, usableHeight, rowCount, gap)
		for row := range rowCount {
			inRow := min(cols, n-row*cols)
			cells := spans(0, screenWidth, inRow, gap)
			for col := range inRow {
				layouts = append(layouts, TileLayout{X: cells[col].Pos, Y: rows[row].Pos, Width: cells[col].Size, Height: rows[row].Size})
			}
		}
	}
	return layouts
}

// Neighbour focus in every master position and with more than one master: a
// step always lands on a pane that touches the one it left.
func TestNeighbourOnMasterPositions(t *testing.T) {
	for _, pos := range MasterPositions {
		for _, count := range []int{1, 2} {
			for n := 2; n <= 7; n++ {
				t.Run(fmt.Sprintf("%s/%d masters/%d panes", pos, count, n), func(t *testing.T) {
					rects := map[int]Rect{}
					p := MasterParams{Position: pos, Count: count, Gap: 1}
					for i, l := range CalculateMasterLayout(n, 160, 46, 0, p) {
						rects[i] = Rect{l.X, l.Y, l.Width, l.Height}
					}
					checkEveryStep(t, rects, 2)
				})
			}
		}
	}
}
