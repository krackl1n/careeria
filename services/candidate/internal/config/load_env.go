package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/subosito/gotenv"
)

// An exported environment wins over .env; look up to the workspace root so
// make run-candidate and go -C services/candidate run behave identically.
func loadDotEnv() error {
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	for {
		file := filepath.Join(dir, ".env")
		if _, err := os.Stat(file); err == nil {
			if err := gotenv.Load(file); err != nil {
				return fmt.Errorf("load candidate .env: %w", err)
			}
			return nil
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		if _, err := os.Stat(filepath.Join(dir, "go.work")); err == nil {
			return nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return nil
		}
		dir = parent
	}
}
