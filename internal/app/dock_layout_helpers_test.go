package app

import "github.com/Gaurav-Gosain/tuios/internal/config"

// startLeftDock lists the workspace strip on the left and the session controls
// on the right, an arrangement a [dock] table can ask for. Tests that measure
// those cells from that end use it.
func startLeftDock() *config.UserConfig {
	cfg := config.DefaultConfig()
	cfg.Dock.Left = &[]string{"mode", "workspaces", "trail", "tape"}
	cfg.Dock.Right = &[]string{"transfers", "notifications", "copy-help", "awake", "cpu", "ram", "clock", "session-controls"}
	return cfg
}
