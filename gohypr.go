package gohypr

import (
	"fmt"
	"os"
	"path/filepath"
)

func hyprSocketBasePath() (string, error) {
	runtimeDir := os.Getenv("XDG_RUNTIME_DIR")
	if runtimeDir == "" {
		return "", fmt.Errorf("XDG_RUNTIME_DIR not set")
	}
	hyprInstance := os.Getenv("HYPRLAND_INSTANCE_SIGNATURE")
	if hyprInstance == "" {
		return "", fmt.Errorf("HYPRLAND_INSTANCE_SIGNATURE not set")
	}
	return filepath.Join(runtimeDir, "hypr", hyprInstance), nil
}
