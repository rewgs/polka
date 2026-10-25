package utils

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// CheckDirAccess checks if path is accessible.
func CheckDirAccess(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("directory does not exist: %w", err)
		}
		if errors.Is(err, fs.ErrPermission) {
			return fmt.Errorf("permission denied: %w", err)
		}
		return err
	}

	if !info.IsDir() {
		return fmt.Errorf("path is not a directory")
	}

	return nil
}

// GetDirsWithConfig returns all subdirectories in root that contain file in the root of the subdirectory.
func GetDirsWithFile(root string, targetFilename string) ([]string, error) {
	var dirs []string

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		// If the current entry is a file matching our target filename
		if !d.IsDir() && d.Name() == targetFilename {
			// Add the parent directory of this file
			dirs = append(dirs, filepath.Dir(path))
		}
		return nil
	})

	return dirs, err
}
