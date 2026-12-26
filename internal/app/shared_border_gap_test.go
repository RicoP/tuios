package app

func paintMarkers(m *OS) {
	for i, w := range m.Windows {
		w.LockIO()
		_, _ = w.Terminal.Write([]byte(paneMarker(i)))
		w.UnlockIO()
		w.MarkContentDirty()
	}
}
