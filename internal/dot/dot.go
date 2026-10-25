package dot

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// Dot represents a directory containing configuration files and setup scripts for an application.
// The minimum required contents are:
// - dots dir
// - README.md file
// - polka.json file
type Dot struct {
	Name       string
	Root       string
	DotsDir    string
	ReadmeFile string
	ConfigFile string
}

// Init performs all initialiation functions for a new Dot -- creates dots dir, a blank README.md file, and a bare polka.json config file.
func (d *Dot) Init() error {
	// 0755 sets standard permissions (owner: read/write/execute, group/others: read/execute)
	err := os.Mkdir(d.DotsDir, 0755)
	if err != nil {
		if errors.Is(err, fs.ErrExist) {
			return fmt.Errorf("dots dir of %s already exists: %s", d.Name, d.DotsDir)
		} else {
			return err
		}
	}

	// README.md file
	//
	// O_CREATE: create a new readmeFile if none exists
	// O_EXCL: used with O_CREATE, readmeFile must not exist
	// O_WRONLY: open for writing only
	readmeFile, err := os.OpenFile(d.ReadmeFile, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0666)
	if err != nil {
		if os.IsExist(err) {
			return fmt.Errorf("file already exists: %s", readmeFile.Name())
		} else {
			return fmt.Errorf("error opening file: %w", err)
		}
	}
	defer readmeFile.Close()

	// polka.json config file
	//
	// O_CREATE: create a new readmeFile if none exists
	// O_EXCL: used with O_CREATE, readmeFile must not exist
	// O_WRONLY: open for writing only
	configFile, err := os.OpenFile(d.ConfigFile, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0666)
	if err != nil {
		if os.IsExist(err) {
			return fmt.Errorf("file already exists: %s", configFile.Name())
		} else {
			return fmt.Errorf("error opening file: %w", err)
		}
	}
	d.startConfigfile()
	defer configFile.Close()

	return nil
}

// startConfigFile writes the bare minimum required for a polka.json file:
// "name": <name>
func (d *Dot) startConfigfile() {
}

// NewDot returns a newly-instantiated Dot struct. Does not perform any filesystem operations.
func NewDot(name string, root string) (*Dot, error) {
	return &Dot{
		Name:       name,
		Root:       root,
		DotsDir:    filepath.Join(root, "dots"),
		ReadmeFile: filepath.Join(root, "README.md"),
		ConfigFile: filepath.Join(root, "polka.json"),
	}, nil
}

func checkDirAccess(path string) error {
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
