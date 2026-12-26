package app

import "github.com/Gaurav-Gosain/tuios/internal/config"

func startLeftDock() *config.UserConfig {
	cfg := config.DefaultConfig()
	cfg.Dock.Left = &[]string{"mode", "workspaces", "trail", "tape"}
	cfg.Dock.Right = &[]string{"transfers", "notifications", "copy-help", "awake", "cpu", "ram", "clock", "session-controls"}
	return cfg
}
