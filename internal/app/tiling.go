package app

const (
	edgeTolerance = 2
	swapTolerance = 5
)

// Direction represents a cardinal direction for window operations
type Direction int

const (
	DirLeft Direction = iota
	DirRight
	DirUp
	DirDown
)
