package app

func (m *OS) separatorGap() int {

	return m.PaneGap
}

// SeparatorGap is separatorGap for the input package, whose shared-border drag
// gestures have to know which cells between two panes are the divider.
func (m *OS) SeparatorGap() int { return m.separatorGap() }
