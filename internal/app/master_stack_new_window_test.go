package app

func boxes(m *OS) [][4]int {
	out := make([][4]int, 0, len(m.Windows))
	for _, w := range m.Windows {
		out = append(out, [4]int{w.X, w.Y, w.Width, w.Height})
	}
	return out
}
