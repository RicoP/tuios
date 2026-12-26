package input

import (
	"sync/atomic"

	"github.com/Gaurav-Gosain/tuios/internal/app"
)

func countDaemonResizes(m *app.OS) *atomic.Int64 {
	var n atomic.Int64
	for _, win := range m.Windows {
		win.DaemonResizeFunc = func(_, _ int) error {
			n.Add(1)
			return nil
		}
	}
	return &n
}
