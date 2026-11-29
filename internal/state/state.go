// Package state reads and writes Polka's per-machine state: which theme is applied, and which
// host config each Dot uses when this machine has none of its own.
//
// State lives in ~/.local/state/polka. $XDG_STATE_HOME is deliberately ignored: application
// configs point at theme files in this directory by literal path (some, like fuzzel's include
// and wayle's imports, can't expand variables), so Polka must agree with them on where it is.
package state

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Dir returns Polka's state directory, ~/.local/state/polka.
func Dir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "state", "polka"), nil
}

// ThemeDir returns the directory holding theme state under dir.
func ThemeDir(dir string) string {
	return filepath.Join(dir, "theme")
}

// CurrentTheme returns the name of the applied theme, or "" if none has been applied.
func CurrentTheme(dir string) (string, error) {
	data, err := os.ReadFile(filepath.Join(ThemeDir(dir), "current"))
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}

// SetCurrentTheme records name as the applied theme.
func SetCurrentTheme(dir, name string) error {
	return WriteFileAtomic(filepath.Join(ThemeDir(dir), "current"), []byte(name+"\n"))
}

// EmptyFile returns the path of an empty file that theme layers without a file are linked to,
// creating it if needed. (Not /dev/null: some applications, like ghostty, refuse to read
// character devices.)
func EmptyFile(dir string) (string, error) {
	path := filepath.Join(ThemeDir(dir), "empty")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return "", err
	}
	return path, f.Close()
}

// Hosts maps a Dot's name to the host config it uses on this machine, for Dots where this
// machine has no host config of its own and another host's is used as-is.
type Hosts map[string]string

func hostsFile(dir string) string {
	return filepath.Join(dir, "hosts.json")
}

// LoadHosts reads the saved host choices. A missing file means no choices yet.
func LoadHosts(dir string) (Hosts, error) {
	data, err := os.ReadFile(hostsFile(dir))
	if errors.Is(err, fs.ErrNotExist) {
		return Hosts{}, nil
	}
	if err != nil {
		return nil, err
	}
	hosts := Hosts{}
	if err := json.Unmarshal(data, &hosts); err != nil {
		return nil, err
	}
	return hosts, nil
}

// Save writes the host choices.
func (h Hosts) Save(dir string) error {
	data, err := json.MarshalIndent(h, "", "    ") // map keys are sorted
	if err != nil {
		return err
	}
	return WriteFileAtomic(hostsFile(dir), append(data, '\n'))
}

// WriteFileAtomic writes data to path via a temporary file and a rename, creating parent
// directories as needed. If path is a symlink, the link itself is replaced; its target is never
// written through.
func WriteFileAtomic(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".polka-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // no-op after a successful rename
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o644); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// SymlinkAtomic makes link a symlink to target, replacing whatever link is (a file or another
// symlink) in one rename. Creates link's parent directories as needed.
func SymlinkAtomic(target, link string) error {
	if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
		return err
	}
	tmp := filepath.Join(filepath.Dir(link), "."+filepath.Base(link)+".polka-tmp")
	os.Remove(tmp)
	if err := os.Symlink(target, tmp); err != nil {
		return err
	}
	if err := os.Rename(tmp, link); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}
