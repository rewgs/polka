package dot

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
)

// Dot represents a directory containing configuration files and setup scripts for an application.
// The minimum required contents are:
// - dots dir
// - README.md file
// - dot.json file
type Dot struct {
	Name       string
	Root       string
	DotsDir    string
	ReadmeFile string
	ConfigFile string
}

// Init performs all initialiation functions for a new Dot -- creates dots dir, a blank README.md file, and a bare dot.json config file.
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
	d.startReadmeFile()
	defer readmeFile.Close()

	// dot.json config file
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

// Setup runs the Dot's setup script as specified by its dot.json file.
func (d *Dot) Setup() error {
}

func (d *Dot) GetConfigData() (*ConfigData, error) {
	data, err := os.ReadFile(d.ConfigFile)
	if err != nil {
		return nil, err
	}

	var configData ConfigData
	if err := json.Unmarshal(data, &configData); err != nil {
		return nil, err
	}

	return &configData, nil
}

func (d *Dot) getSetupScript() (string, error) {
	configData, err := d.GetConfigData()
	if err != nil {
		return "", err
	}
}

// startConfigFile writes the bare minimum required for a dot.json file:
// "name": <name>
func (d *Dot) startConfigfile() {
	// TODO:
}

// startReadmeFile writes the bare minimum required for a dot's README.md file:
// # <name>
func (d *Dot) startReadmeFile() {
	// TODO:
}

// NewDot returns a newly-instantiated Dot struct. Does not perform any filesystem operations.
func NewDot(name string, root string) (*Dot, error) {
	return &Dot{
		Name:       name,
		Root:       root,
		DotsDir:    filepath.Join(root, "dots"),
		ReadmeFile: filepath.Join(root, "README.md"),
		ConfigFile: filepath.Join(root, "dot.json"),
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
