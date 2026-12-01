package dot

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// OSes are the operating systems a dot.json can name (runtime.GOOS values).
var OSes = []string{"darwin", "linux", "windows"}

// Setup is the "setup" section of a dot.json file. It's either a script, which is then all there
// is to setting the Dot up:
//
//	"setup": "scripts/setup.sh"
//
// or a description of what to do:
//
//	"setup": {"config": ..., "dependencies": ..., "script": ...}
type Setup struct {
	// Config is where the Dot's config goes.
	Config *Entries `json:"config,omitempty"`

	// Dependencies are fetched, if they aren't there already.
	Dependencies []Dependency `json:"dependencies,omitempty"`

	// Script runs last, for what the rest can't express.
	Script Script `json:"script"`
}

func (s *Setup) UnmarshalJSON(data []byte) error {
	switch first(data) {
	case '"':
		return s.Script.UnmarshalJSON(data)
	case '{':
		type plain Setup // without this method
		return strictUnmarshal(data, (*plain)(s))
	}
	return errors.New("setup must be a script or an object")
}

// Entry is one thing to put in place: a symlink at Dst pointing at a file or directory of the
// Dot's.
type Entry struct {
	// Src is a path inside the source folder. Empty means the whole folder.
	Src string `json:"src,omitempty"`

	// Dst is the exact path of the link. Absolute, or starting with "~/".
	Dst string `json:"dst"`

	// Host makes the source folder this host's config directory, instead of config/.
	Host bool `json:"host,omitempty"`

	// Contents links each (non-hidden) item inside the source into the directory Dst, instead of
	// linking the source itself.
	Contents bool `json:"contents,omitempty"`
}

// Entries is the "config" part of setup: where the Dot's config goes. It's one of
//
//	"~/.config/kitty"                    the whole source folder
//	[{"src": ..., "dst": ...}, ...]      a list of entries
//	{"linux": ..., "darwin": ...}        either of the above, per OS
//
// In the string form, the source folder is the host's if the Dot has per-host configs ("hosts"),
// and config/ otherwise.
type Entries struct {
	all  *entryList
	byOS map[string]*entryList
}

type entryList struct {
	dst     string // the string form
	entries []Entry
}

func (l *entryList) UnmarshalJSON(data []byte) error {
	switch first(data) {
	case '"':
		return json.Unmarshal(data, &l.dst)
	case '[':
		return strictUnmarshal(data, &l.entries)
	}
	return errors.New("config must be a destination or a list of entries")
}

func (e *Entries) UnmarshalJSON(data []byte) error {
	if first(data) == '{' {
		return strictUnmarshal(data, &e.byOS)
	}
	e.all = &entryList{}
	return e.all.UnmarshalJSON(data)
}

// EntriesFor returns the Dot's config entries on goos, and false if it has none there.
func (c *Config) EntriesFor(goos string) ([]Entry, bool) {
	if c.Setup == nil || c.Setup.Config == nil {
		return nil, false
	}
	list := c.Setup.Config.all
	if list == nil {
		list = c.Setup.Config.byOS[goos]
	}
	if list == nil {
		return nil, false
	}
	if list.dst != "" {
		return []Entry{{Dst: list.dst, Host: c.Hosts != ""}}, true
	}
	return list.entries, true
}

// Dependency is something the Dot's config needs that isn't in the dotfiles (e.g. tmux's plugin
// manager). It's fetched once; if Dst exists, it's left alone.
type Dependency struct {
	// Git is the URL of a git repository to clone.
	Git string `json:"git"`
	// Dst is where to put it. Absolute, or starting with "~/".
	Dst string `json:"dst"`
}

func validDst(dst string) error {
	switch {
	case dst == "":
		return errors.New("dst: required")
	case dst == "~" || strings.HasPrefix(dst, "~/") || path.IsAbs(dst) || filepath.IsAbs(dst):
		return nil
	}
	return fmt.Errorf("dst: %q must be absolute or start with ~/", dst)
}

func (c *Config) validateSetup() error {
	s := c.Setup
	if s == nil {
		return nil
	}
	var errs []error
	check := func(where string, l *entryList) {
		if l == nil {
			errs = append(errs, fmt.Errorf("%s: must be a destination or a list of entries", where))
			return
		}
		if l.entries == nil {
			if err := validDst(l.dst); err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", where, err))
			} else if l.dst == "~" {
				errs = append(errs, fmt.Errorf("%s: can't replace the home directory", where))
			}
			return
		}
		for i, e := range l.entries {
			at := fmt.Sprintf("%s[%d]", where, i)
			if err := validDst(e.Dst); err != nil {
				errs = append(errs, fmt.Errorf("%s.%w", at, err))
			}
			if e.Dst == "~" && !e.Contents {
				errs = append(errs, fmt.Errorf("%s.dst: can't replace the home directory", at))
			}
			if e.Src != "" && !filepath.IsLocal(filepath.FromSlash(e.Src)) {
				errs = append(errs, fmt.Errorf("%s.src: %q must be a path inside the source folder", at, e.Src))
			}
			if e.Host && c.Hosts == "" {
				errs = append(errs, fmt.Errorf("%s.host: needs \"hosts\" to be set", at))
			}
		}
	}
	if s.Config != nil {
		if s.Config.byOS == nil {
			check("setup.config", s.Config.all)
		}
		for goos, l := range s.Config.byOS {
			errs = append(errs, validOS("setup.config", goos))
			check("setup.config."+goos, l)
		}
	}
	for i, d := range s.Dependencies {
		if d.Git == "" || strings.HasPrefix(d.Git, "-") {
			errs = append(errs, fmt.Errorf("setup.dependencies[%d].git: invalid URL %q", i, d.Git))
		}
		if err := validDst(d.Dst); err != nil {
			errs = append(errs, fmt.Errorf("setup.dependencies[%d].%w", i, err))
		}
	}
	for goos := range s.Script.ByOS {
		errs = append(errs, validOS("setup.script", goos))
	}
	if s.Config == nil && len(s.Dependencies) == 0 && s.Script.All == "" && len(s.Script.ByOS) == 0 {
		errs = append(errs, errors.New("setup: needs a config, dependencies, or a script"))
	}
	return errors.Join(errs...)
}

func validOS(where, goos string) error {
	if slices.Contains(OSes, goos) {
		return nil
	}
	return fmt.Errorf("%s: unknown OS %q (use %s)", where, goos, strings.Join(OSes, ", "))
}

func first(data []byte) byte {
	if data = bytes.TrimSpace(data); len(data) > 0 {
		return data[0]
	}
	return 0
}

// strictUnmarshal is json.Unmarshal, but unknown keys are errors.
func strictUnmarshal(data []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return err
	}
	if _, err := dec.Token(); err != io.EOF {
		return errors.New("unexpected data after the end of the JSON")
	}
	return nil
}
