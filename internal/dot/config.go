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
	Path   string `json:"-"`                 // Path is the path to the dot.json file this Config was loaded from.
	Schema string `json:"$schema,omitempty"` // Schema is the JSON Schema editors check the file against. Polka ignores it.
	Name   string `json:"name"`              // Name is the name of the application. Defaults to the name of the directory containing dot.json.
	Exe    string `json:"exe,omitempty"`     // Exe is the application's executable, if it differs from Name (e.g. neovim vs nvim).
	Hosts  string `json:"hosts,omitempty"`   // Hosts is the directory, relative to the Dot's root, that contains one subdirectory per host (e.g. "config", or "config/lua/machines"). Empty if the Dot has no per-host configs.
	Setup  *Setup `json:"setup,omitempty"`   // Setup is how the Dot is put in place. Nil if polka doesn't set it up.
	Theme  *Theme `json:"theme,omitempty"`   // Theme describes how the Dot's theme is switched. Nil if the Dot isn't themable.
}

// Script is either one script for every OS, or one per OS (keyed by runtime.GOOS values:
// "darwin", "linux", "windows").
//
//	"script": "scripts/setup.sh"
//	"script": {"darwin": "scripts/setup.sh", "linux": "scripts/setup.sh", "windows": "scripts/setup.ps1"}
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

	// StrategyRepoint points target, a symlink the application's config already reads (usually
	// one setup made), at the last existing layer. For applications whose themes are chosen by
	// a whole config file, like a tmux file that declares a TPM theme plugin. Only a symlink (or
	// nothing) at target is ever replaced.
	StrategyRepoint Strategy = "repoint"
)

// Theme is the "theme" section of a dot.json file.
//
// How an application's theme is changed is up to the application, so a Dot either runs its own
// script, or names one of the built-in strategies for the common cases:
//
//   - Script (no Strategy): Themes lists the themes the Dot has, and Script (by default
//     scripts/theme.sh) applies one of them.
//   - Strategy: Layers and Target say which files go where; the Dot has a theme when its base
//     layer file for it exists. Layer paths are relative to the Dot's root (Target may also
//     start with "~/" or be absolute) and may contain the placeholders {theme} and {host}.
//
// Which themes exist is configured once, in polka's own config (see internal/polka).
type Theme struct {
	Strategy Strategy `json:"strategy,omitempty"`

	Layers Layers `json:"layers,omitzero"`

	// Target is where the layers end up: a directory for StrategyLink, a file otherwise.
	Target string `json:"target,omitempty"`

	// Script applies a theme, for Dots without a Strategy. Relative to the Dot's root;
	// DefaultThemeScript if empty.
	Script string `json:"script,omitempty"`

	// Themes maps each theme the Dot has (polka's name for it) to the application's own name
	// for it, which is passed to Script. For Dots without a Strategy; required for them.
	Themes map[string]string `json:"themes,omitempty"`

	// Reload is a shell command, run from the Dot's root, that makes a running application
	// pick up the new theme. Optional.
	Reload string `json:"reload,omitempty"`
}

// DefaultThemeScript is the script a Dot without a Strategy runs to apply a theme.
const DefaultThemeScript = "scripts/theme.sh"

// UsesScript reports whether the Dot applies themes with its own script, not a Strategy.
func (t *Theme) UsesScript() bool { return t.Strategy == "" }

// ScriptPath returns the Dot's theme script, relative to its root.
func (t *Theme) ScriptPath() string {
	if t.Script != "" {
		return t.Script
	}
	return DefaultThemeScript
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
	if t.UsesScript() {
		return t.validateScript()
	}
	return t.validateStrategy()
}

func (t *Theme) validateScript() error {
	var errs []error
	if len(t.Themes) == 0 {
		errs = append(errs, errors.New("theme.themes: required without a strategy"))
	}
	for name := range t.Themes {
		if name == "" {
			errs = append(errs, errors.New("theme.themes: a theme name is empty"))
		}
	}
	if t.Layers != (Layers{}) || t.Target != "" {
		errs = append(errs, errors.New("theme.layers, theme.target: only with a strategy"))
	}
	if filepath.IsAbs(t.Script) || strings.HasPrefix(t.Script, "~") {
		errs = append(errs, errors.New("theme.script: must be relative to the dot's root"))
	}
	return errors.Join(errs...)
}

func (t *Theme) validateStrategy() error {
	var errs []error
	if !slices.Contains([]Strategy{StrategyLink, StrategyConcat, StrategyCopy, StrategyRepoint}, t.Strategy) {
		errs = append(errs, fmt.Errorf("theme.strategy: must be %q, %q, %q, or %q, not %q",
			StrategyLink, StrategyConcat, StrategyCopy, StrategyRepoint, t.Strategy))
	}
	if t.Script != "" || len(t.Themes) > 0 {
		errs = append(errs, errors.New("theme.script, theme.themes: only without a strategy"))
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
