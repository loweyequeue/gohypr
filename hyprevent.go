package gohypr

import "path/filepath"

type GoHyprEventListener struct {
}

func hyprEventSocketPath() (string, error) {
	baseDir, err := hyprSocketBasePath()
	if err != nil {
		return "", err
	}
	return filepath.Join(baseDir, ".socket2.sock"), nil
}

func NewGoHyprEventListener() (*GoHyprEventListener, error) {
	// TODO: events in the future
	_, _ = hyprEventSocketPath()
	return &GoHyprEventListener{}, nil
}
