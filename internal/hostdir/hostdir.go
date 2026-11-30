// Package hostdir finds the per-host config directory a Dot uses on this machine.
//
// A Dot with per-host configs keeps one subdirectory per host in its hosts directory (e.g.
// config/rewgs-x1c11). If the current host has none, Resolve asks which existing host's config
// to use instead: either as-is, or as a copy that becomes this host's own config.
package hostdir

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// ErrNotFound is returned by Find when the host has no directory.
var ErrNotFound = errors.New("no config for host")

// NotHosts are names of directories that can sit next to host directories but aren't hosts.
var NotHosts = []string{"common", "themes"}

// Current returns this machine's short hostname (without any domain, e.g. ".local").
func Current() (string, error) {
	name, err := os.Hostname()
	if err != nil {
		return "", err
	}
	short, _, _ := strings.Cut(name, ".")
	return short, nil
}

// List returns the names of the host directories in hostsDir, sorted. Symlinks to directories
// count; NotHosts and hidden directories don't.
func List(hostsDir string) ([]string, error) {
	entries, err := os.ReadDir(hostsDir)
	if err != nil {
		return nil, err
	}
	var hosts []string
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".") || slices.Contains(NotHosts, name) {
			continue
		}
		if isDir(filepath.Join(hostsDir, name)) {
			hosts = append(hosts, name)
		}
	}
	slices.Sort(hosts)
	return hosts, nil
}

// Find returns the path to host's directory in hostsDir, or ErrNotFound.
func Find(hostsDir, host string) (string, error) {
	path := filepath.Join(hostsDir, host)
	if !isDir(path) {
		return "", fmt.Errorf("%w %q in %s", ErrNotFound, host, hostsDir)
	}
	return path, nil
}

// Action is what to do with the host config chosen as a base.
type Action int

const (
	// Use uses the chosen host's config as-is.
	Use Action = iota
	// Copy copies the chosen host's config to a new directory for this host.
	Copy
)

// Prompter asks the questions Resolve needs answered when a host has no config.
type Prompter interface {
	// ChooseBase returns which of candidates to base host's config on.
	ChooseBase(host string, candidates []string) (string, error)
	// ChooseAction returns whether to use base's config as-is or copy it for host.
	ChooseAction(base, host string) (Action, error)
}

// Result is the host directory Resolve settled on.
type Result struct {
	// Host is the name of the directory used. It differs from the requested host when another
	// host's config is used as-is, so it's what {host} should expand to.
	Host string
	// Path is the directory's path.
	Path string
	// Copied is true if the directory was just created by copying another host's config.
	Copied bool
}

// Resolve returns host's directory in hostsDir. If there is none, it asks p which existing
// host's config to base it on, and whether to use that config as-is or copy it.
func Resolve(hostsDir, host string, p Prompter) (Result, error) {
	if path, err := Find(hostsDir, host); err == nil {
		return Result{Host: host, Path: path}, nil
	}

	candidates, err := List(hostsDir)
	if err != nil {
		return Result{}, err
	}
	if len(candidates) == 0 {
		return Result{}, fmt.Errorf("no host configs in %s to base %q on", hostsDir, host)
	}

	base, err := p.ChooseBase(host, candidates)
	if err != nil {
		return Result{}, err
	}
	if !slices.Contains(candidates, base) {
		return Result{}, fmt.Errorf("invalid choice %q: not one of %s", base, strings.Join(candidates, ", "))
	}

	action, err := p.ChooseAction(base, host)
	if err != nil {
		return Result{}, err
	}
	switch action {
	case Use:
		return Result{Host: base, Path: filepath.Join(hostsDir, base)}, nil
	case Copy:
		dst := filepath.Join(hostsDir, host)
		if err := CopyDir(filepath.Join(hostsDir, base), dst); err != nil {
			return Result{}, err
		}
		return Result{Host: host, Path: dst, Copied: true}, nil
	default:
		return Result{}, fmt.Errorf("unknown action %d", action)
	}
}

// CopyDir copies the directory tree at src to dst, which must not exist. Symlinks are copied
// as symlinks with the same target, so relative links (e.g. "common -> ../common") still
// resolve from the copy. File permissions are kept.
func CopyDir(src, dst string) error {
	if _, err := os.Lstat(dst); err == nil {
		return fmt.Errorf("%s already exists", dst)
	}
	src = filepath.Clean(src)
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)

		info, err := d.Info()
		if err != nil {
			return err
		}
		switch {
		case d.Type()&fs.ModeSymlink != 0:
			link, err := os.Readlink(path)
			if err != nil {
				return err
			}
			return os.Symlink(link, target)
		case d.IsDir():
			return os.Mkdir(target, info.Mode().Perm())
		case d.Type().IsRegular():
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			return os.WriteFile(target, data, info.Mode().Perm())
		default:
			return fmt.Errorf("can't copy %s: unsupported file type %s", path, d.Type())
		}
	})
}

// isDir reports whether path is a directory, following symlinks.
func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
