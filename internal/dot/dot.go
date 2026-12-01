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
// - config dir
// - README.md file
// - dot.json file
type Dot struct {
	Name       string
	Root       string
	ReadmeFile string
	ConfigDir  string // The application's config files
	DotFile    string // The dot.json file
	ParentDir  string // NOTE: Always check for zero value when reading this.
}

// Init performs all initialiation functions for a new Dot -- creates config dir, a blank README.md file, and a bare dot.json config file.
func (d *Dot) Init() error {
	// 0755 sets standard permissions (owner: read/write/execute, group/others: read/execute)
	err := os.Mkdir(d.ConfigDir, 0755)
	if err != nil {
		if errors.Is(err, fs.ErrExist) {
			return fmt.Errorf("config dir of %s already exists: %s", d.Name, d.ConfigDir)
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

	// TODO: Maybe make this a member function? Like how polka.App is doing it.
	//
	// dot.json config file
	//
	// O_CREATE: create a new readmeFile if none exists
	// O_EXCL: used with O_CREATE, readmeFile must not exist
	// O_WRONLY: open for writing only
	configFile, err := os.OpenFile(d.DotFile, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0666)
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

// Config loads and validates the Dot's dot.json file.
func (d *Dot) Config() (*Config, error) {
	return LoadConfig(d.DotFile)
}

// TODO:
//
// func (d *Dot) getSetupScript() (string, error) {
// 	configData, err := d.GetConfigData()
// 	if err != nil {
// 		return "", err
// 	}
// }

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
func NewDot(name string, root string, opts ...option) (*Dot, error) {
	d := Dot{
		Name:       name,
		Root:       root,
		ConfigDir:  filepath.Join(root, "config"),
		ReadmeFile: filepath.Join(root, "README.md"),
		DotFile:    filepath.Join(root, "dot.json"),
	}

	for _, opt := range opts {
		opt(&d)
	}

	return &d, nil
}

// option defines a function that modifies a Dot
type option func(*Dot)

func WithParentDir(parentDir string) option {
	return func(d *Dot) {
		d.ParentDir = parentDir
	}
}
