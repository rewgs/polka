package dot

import (
	"path/filepath"
	"sort"
)

// Loaded is a Dot whose dot.json has been read.
type Loaded struct {
	// Root is the Dot's directory (the one containing dot.json).
	Root   string
	Config *Config
}

// Discover loads every dot.json directly inside dotfilesDir's subdirectories
// (<dotfilesDir>/<app>/dot.json), sorted by directory. Dots whose dot.json can't be loaded are
// returned as errors alongside the ones that could.
func Discover(dotfilesDir string) ([]Loaded, []error) {
	paths, err := filepath.Glob(filepath.Join(dotfilesDir, "*", "dot.json"))
	if err != nil {
		return nil, []error{err}
	}
	sort.Strings(paths)

	var dots []Loaded
	var errs []error
	for _, path := range paths {
		c, err := LoadConfig(path)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		dots = append(dots, Loaded{Root: filepath.Dir(path), Config: c})
	}
	return dots, errs
}
