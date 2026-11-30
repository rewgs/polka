package dot

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Loaded is a Dot whose dot.json has been read.
type Loaded struct {
	// Root is the Dot's directory (the one containing dot.json).
	Root string
	// Path is Root relative to the dotfiles directory, with forward slashes (e.g. "shells/zsh").
	Path   string
	Config *Config
}

// Discover loads every Dot in dotfilesDir, sorted by path. A Dot is a directory with a dot.json,
// at any depth, except that Discover doesn't look inside
//
//   - a Dot: Dots don't nest.
//   - hidden directories.
//   - other git repositories (submodules, vendored plugins). Their dot.json files aren't the
//     user's, and setup runs scripts.
//   - symlinks.
//
// Dots that can't be loaded, or that share a name, are returned as errors alongside the rest.
func Discover(dotfilesDir string) ([]Loaded, []error) {
	var dots []Loaded
	var errs []error

	var search func(rel string)
	search = func(rel string) {
		dir := filepath.Join(dotfilesDir, filepath.FromSlash(rel))
		entries, err := os.ReadDir(dir)
		if err != nil {
			errs = append(errs, err)
			return
		}
		if rel != "" {
			if slices.ContainsFunc(entries, func(e os.DirEntry) bool { return e.Name() == ".git" }) {
				return
			}
			if info, err := os.Stat(filepath.Join(dir, "dot.json")); err == nil && !info.IsDir() {
				c, err := LoadConfig(filepath.Join(dir, "dot.json"))
				if err != nil {
					errs = append(errs, err)
					return
				}
				dots = append(dots, Loaded{Root: dir, Path: rel, Config: c})
				return
			}
		}
		for _, e := range entries {
			// DirEntry.IsDir is false for symlinks, even ones to directories.
			if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
				search(strings.TrimPrefix(rel+"/"+e.Name(), "/"))
			}
		}
	}
	search("")

	// Names identify Dots in saved state, so a shared one can't be trusted to mean either.
	paths := map[string][]string{}
	for _, d := range dots {
		paths[d.Config.Name] = append(paths[d.Config.Name], d.Path)
	}
	var unique []Loaded
	reported := map[string]bool{}
	for _, d := range dots {
		name := d.Config.Name
		if len(paths[name]) == 1 {
			unique = append(unique, d)
		} else if !reported[name] {
			reported[name] = true
			errs = append(errs, fmt.Errorf("these dots are all named %q: %s; give them different names", name, strings.Join(paths[name], ", ")))
		}
	}
	slices.SortFunc(unique, func(a, b Loaded) int { return strings.Compare(a.Path, b.Path) })
	return unique, errs
}

// ErrNotFound is returned by Find when no Dot matches.
var ErrNotFound = errors.New("no such dot")

// Find returns the Dot that ref refers to: by name, else by path in the dotfiles directory, else
// by directory name, if only one Dot's matches.
func Find(dots []Loaded, ref string) (Loaded, error) {
	for _, d := range dots {
		if d.Config.Name == ref {
			return d, nil
		}
	}
	path := strings.TrimSuffix(filepath.ToSlash(filepath.Clean(ref)), "/")
	var matches []Loaded
	for _, d := range dots {
		if d.Path == path {
			return d, nil
		}
		if filepath.Base(d.Root) == ref {
			matches = append(matches, d)
		}
	}
	switch len(matches) {
	case 0:
		return Loaded{}, fmt.Errorf("%w: %q", ErrNotFound, ref)
	case 1:
		return matches[0], nil
	}
	var names []string
	for _, d := range matches {
		names = append(names, d.Path)
	}
	return Loaded{}, fmt.Errorf("%q could be any of: %s; use a name or path", ref, strings.Join(names, ", "))
}
