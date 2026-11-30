package dot

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// Config represents a Dot's dot.json config file.
type Config struct {
	// Path is the path to the dot.json file this Config was loaded from.
	Path string `json:"-"`

	// Schema is the JSON Schema editors check the file against. Polka ignores it.
	Schema string `json:"$schema,omitempty"`

	// Name is the name of the application. Defaults to the name of the directory containing
	// dot.json.
	Name string `json:"name"`

	// Exe is the application's executable, if it differs from Name (e.g. neovim vs nvim).
	Exe string `json:"exe,omitempty"`

	// Hosts is the directory, relative to the Dot's root, that contains one subdirectory per
	// host (e.g. "config", or "config/lua/machines"). Empty if the Dot has no per-host configs.
	Hosts string `json:"hosts,omitempty"`

	// Config is where the Dot's config goes. Nil if polka doesn't put it in place.
	Config *Entries `json:"config,omitempty"`

	// Dependencies are fetched by setup, before Scripts.Setup runs.
	Dependencies []Dependency `json:"dependencies,omitempty"`

	// Scripts.Setup runs after everything else, for what the rest of dot.json can't express.
	Scripts Scripts `json:"scripts"`

	// Theme describes how the Dot's theme is switched. Nil if the Dot isn't themable.
	Theme *Theme `json:"theme,omitempty"`
}

// Scripts are the scripts a Dot can run, relative to the Dot's root.
type Scripts struct {
	Setup Script `json:"setup"`
}

// Script is either one script for every OS, or one per OS (keyed by runtime.GOOS values:
// "darwin", "linux", "windows").
//
//	"setup": "scripts/setup.sh"
//	"setup": {"darwin": "scripts/setup.sh", "linux": "scripts/setup.sh", "windows": "scripts/setup.ps1"}
type Script struct {
	All  string
	ByOS map[string]string
}

func (s *Script) UnmarshalJSON(data []byte) error {
	var all string
	if err := json.Unmarshal(data, &all); err == nil {
		s.All = all
		return nil
	}
	var byOS map[string]string
	if err := json.Unmarshal(data, &byOS); err != nil {
		return errors.New("script must be a string or an object mapping OS to script")
	}
	s.ByOS = byOS
	return nil
}

func (s Script) MarshalJSON() ([]byte, error) {
	if s.ByOS != nil {
		return json.Marshal(s.ByOS)
	}
	return json.Marshal(s.All)
}

// For returns the script for goos, and whether there is one.
func (s Script) For(goos string) (string, bool) {
	if s.ByOS != nil {
		script, ok := s.ByOS[goos]
		return script, ok && script != ""
	}
	return s.All, s.All != ""
}

// Strategy is how a Dot's theme layers are turned into something the application reads.
type Strategy string

const (
	// StrategyLink symlinks each layer to <target>/<layer><ext>; the application includes all
	// of them. Layers without a file are linked to an empty file.
	StrategyLink Strategy = "link"

	// StrategyConcat writes the existing layers, in order, into one file at target. For
	// applications that can't include files but let later keys win.
	StrategyConcat Strategy = "concat"

	// StrategyCopy copies the last existing layer to target. For applications that can neither
	// include files nor repeat keys.
	StrategyCopy Strategy = "copy"
)

// Theme is the "theme" section of a dot.json file.
//
// Paths are relative to the Dot's root (except target, which may also start with "~/" or be
// absolute) and may contain the placeholders {theme} and {host}.
//
// Which themes exist is configured once, in polka's own config (see internal/polka). A Dot has a
// theme when its base layer file for that theme exists.
type Theme struct {
	Strategy Strategy `json:"strategy"`

	Layers Layers `json:"layers"`

	// Target is where the layers end up: a directory for StrategyLink, a file otherwise.
	Target string `json:"target"`

	// Reload is a shell command, run from the Dot's root, that makes a running application
	// pick up the new theme. Optional.
	Reload string `json:"reload,omitempty"`
}

// Layers are the theme's files, applied in order: Base, then Common, then Host. Only Base is
// required. The Dot has a theme if Base's file for it exists; Common and Host are optional.
type Layers struct {
	// Base is the theme itself.
	Base string `json:"base"`

	// Common holds tweaks shared by every host.
	Common string `json:"common,omitempty"`

	// Host holds tweaks for one host.
	Host string `json:"host,omitempty"`
}

// Layer is one named layer of a Theme.
type Layer struct {
	Name    string
	Pattern string
}

// All returns the layers that are set, in the order they're applied.
func (l Layers) All() []Layer {
	var layers []Layer
	for _, layer := range []Layer{{"base", l.Base}, {"common", l.Common}, {"host", l.Host}} {
		if layer.Pattern != "" {
			layers = append(layers, layer)
		}
	}
	return layers
}

// Validate reports every problem with the Theme at once.
func (t *Theme) Validate() error {
	var errs []error
	if !slices.Contains([]Strategy{StrategyLink, StrategyConcat, StrategyCopy}, t.Strategy) {
		errs = append(errs, fmt.Errorf("theme.strategy: must be %q, %q, or %q, not %q",
			StrategyLink, StrategyConcat, StrategyCopy, t.Strategy))
	}
	if t.Layers.Base == "" {
		errs = append(errs, errors.New("theme.layers.base: required"))
	}
	if strings.Contains(t.Layers.Base, "{host}") {
		// Whether a dot has a theme is decided by its base file existing, which mustn't depend
		// on the host. Host-specific changes belong in the host layer.
		errs = append(errs, errors.New("theme.layers.base: mustn't contain {host}"))
	}
	if t.Target == "" {
		errs = append(errs, errors.New("theme.target: required"))
	}
	for _, layer := range t.Layers.All() {
		if filepath.IsAbs(layer.Pattern) || strings.HasPrefix(layer.Pattern, "~") {
			errs = append(errs, fmt.Errorf("theme.layers.%s: must be relative to the dot's root", layer.Name))
		}
		if !strings.Contains(layer.Pattern, "{theme}") {
			errs = append(errs, fmt.Errorf("theme.layers.%s: must contain {theme}", layer.Name))
		}
	}
	return errors.Join(errs...)
}

// LoadConfig reads and validates the dot.json file at path.
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var c Config
	if err := strictUnmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	c.Path = path

	if c.Name == "" {
		c.Name = filepath.Base(filepath.Dir(path))
	}

	if err := c.Validate(); err != nil {
		return nil, fmt.Errorf("%s:\n%w", path, err)
	}
	return &c, nil
}

// Validate reports every problem with the Config at once.
func (c *Config) Validate() error {
	var errs []error
	if hosts := path.Clean(c.Hosts); c.Hosts != "" && hosts != "config" && !strings.HasPrefix(hosts, "config/") {
		errs = append(errs, fmt.Errorf("hosts: %q must be \"config\" or a directory inside it", c.Hosts))
	}
	errs = append(errs, c.validateSetup())
	if c.Theme != nil {
		errs = append(errs, c.Theme.Validate())
	}
	return errors.Join(errs...)
}
