package dot

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Dot represents an application config directory in a dotfiles repo.
type Dot struct {
	DotsDir    string
	SetupFiles []string
}

func newSetup(name string, fileExt string) (*interpreter, error) {
	l := interpreter{
		Name: name,
		Ext:  fileExt,
	}

	return &l, nil
}

func NewDot(pwd string) (*Dot, error) {
	dotsDir := filepath.Join(pwd)
	can, err := checkDirAccess(dotsDir)
	if err != nil {
		return nil, err
	}
	if !can {
		return nil, fmt.Errorf("error: cannot access %s", dotsDir)
	}

	setupFiles, err := findFilesByNameWithoutExt(pwd, "setup")
	if err != nil {
		return nil, err
	}
	if len(setupFiles) < 1 {
		return nil, fmt.Errorf("error: no setup files found at %s", pwd)
	}

	d := Dot{
		DotsDir:    dotsDir,
		SetupFiles: setupFiles,
	}

	return &d, nil
}

func checkDirAccess(path string) (bool, error) {
	info, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return false, fmt.Errorf("directory does not exist: %w", err)
		}
		if errors.Is(err, fs.ErrPermission) {
			return false, fmt.Errorf("permission denied: %w", err)
		}
		return false, err
	}

	if !info.IsDir() {
		return false, fmt.Errorf("path is not a directory")
	}

	return true, nil
}

func findFilesByNameWithoutExt(root, targetName string) ([]string, error) {
	var results []string

	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()
		// Strip the extension from the filename
		ext := filepath.Ext(name)
		nameWithoutExt := strings.TrimSuffix(name, ext)

		if nameWithoutExt == targetName {
			results = append(results, filepath.Join(root, name))
		}
	}

	return results, nil
}
