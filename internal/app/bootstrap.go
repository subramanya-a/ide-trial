package app

import (
	"os"
	"path/filepath"

	"safecore-desktop/internal/api"
)

type BootstrapService struct {
	appConfigDir string
}

func NewBootstrapService() *BootstrapService {
	configRoot, err := os.UserConfigDir()
	if err != nil || configRoot == "" {
		configRoot = "."
	}
	return &BootstrapService{
		appConfigDir: filepath.Join(configRoot, appDirName),
	}
}

func (s *BootstrapService) Status() api.BootstrapStatus {
	return api.BootstrapStatus{
		AppName:      "SafeCore Desktop",
		DesktopShell: "Wails",
		Frontend:     "Vue 3 + TypeScript",
		Backend:      "Go",
		Phase:        "Phase 10",
		PhaseGoals: []string{
			"Startup and workspace failures surface clearer recovery guidance",
			"Recent workspace handling prunes stale entries and validates folder paths safely",
			"Release candidate builds pass the desktop, frontend, and Go verification flow",
		},
		BridgeAvailable: true,
	}
}
