package polka

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/rewgs/polka/internal/dot"
)

// Config represents polka's own config file, ~/.config/polka.json (see DefaultConfigPath).
// It's meant to be kept in your dotfiles and symlinked into place. Polka isn't a Dot itself.
//
//	{
//	    "dotfiles": "~/dotfiles",
//	    "themes": [
//	        {"name": "onedark"},
//	        {"name": "gruvbox-material", "fallback": "gruvbox"}
//	    ]
//	}
type Config struct {
	Path string
	data *configData
}

// configData represents the structure of the contents of the config file.
type configData struct {
	// Dotfiles is the dotfiles directory. Optional; may start with "~/".
	Dotfiles string `json:"dotfiles,omitempty"`

	// Themes are the themes `polka theme` offers, in order (the order toggle and the menu use).
	Themes []Theme `json:"themes,omitempty"`

	Presets []*Preset `json:"presets,omitempty"`

	// Hosts holds settings for machines, by hostname.
	Hosts map[string]Host `json:"hosts,omitempty"`

	// Install is how the dotfiles install polka. Polka itself doesn't use it.
	Install *Install `json:"install,omitempty"`

	// Schema is the JSON Schema editors check the file against. Polka ignores it.
	Schema string `json:"$schema,omitempty"`
}

// Theme is one entry of the config's "themes" list.
type Theme struct {
	Name string `json:"name"`

	// Fallback is the theme to use for a dot that doesn't have this one. It needn't be listed
	// itself: a theme that's only a fallback (e.g. "gruvbox", for apps without
	// "gruvbox-material") isn't offered on its own. Chains are allowed; loops aren't.
	Fallback string `json:"fallback,omitempty"`
}

// Host is one machine's settings.
type Host struct {
	// Fallback is the host whose config this one uses for dots where it has none of its own.
	Fallback string `json:"fallback,omitempty"`
}

// Install is the config's "install" section.
type Install struct {
	Method string `json:"method"`
}

// DefaultConfigPath returns $XDG_CONFIG_HOME/polka.json, or ~/.config/polka.json.
func DefaultConfigPath() (string, error) {
	if dir := os.Getenv("XDG_CONFIG_HOME"); dir != "" {
		return filepath.Join(dir, "polka.json"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "polka.json"), nil
}

// NewConfig reads and validates the config file at path.
func NewConfig(path string) (*Config, error) {
	contents, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var d configData
	dec := json.NewDecoder(bytes.NewReader(contents))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&d); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	c := &Config{
		Path: path,
		data: &d,
	}
	if err := c.validate(); err != nil {
		return nil, fmt.Errorf("%s:\n%w", path, err)
	}
	return c, nil
}

func (c *Config) validate() error {
	var errs []error
	var seen []string
	for i, t := range c.data.Themes {
		switch {
		case t.Name == "" || strings.ContainsAny(t.Name, `/\`):
			errs = append(errs, fmt.Errorf("themes[%d]: invalid name %q", i, t.Name))
		case slices.Contains(seen, t.Name):
			errs = append(errs, fmt.Errorf("themes[%d]: %q is listed twice", i, t.Name))
		case t.Fallback == t.Name:
			errs = append(errs, fmt.Errorf("themes[%d]: %q falls back to itself", i, t.Name))
		case strings.ContainsAny(t.Fallback, `/\`):
			errs = append(errs, fmt.Errorf("themes[%d]: invalid fallback %q", i, t.Fallback))
		}
		seen = append(seen, t.Name)
	}
	fallbacks := c.Fallbacks()
	for _, t := range c.data.Themes {
		chain := []string{t.Name}
		for next, ok := fallbacks[t.Name]; ok; next, ok = fallbacks[next] {
			if slices.Contains(chain, next) {
				errs = append(errs, fmt.Errorf("themes: fallback loop: %s -> %s", strings.Join(chain, " -> "), next))
				break
			}
			chain = append(chain, next)
		}
	}
	names := []string{}
	for i, p := range c.data.Presets {
		if p == nil || p.Name == "" {
			errs = append(errs, fmt.Errorf("presets[%d]: needs a name", i))
			continue
		}
		if slices.Contains(names, p.Name) {
			errs = append(errs, fmt.Errorf("presets[%d]: %q is listed twice", i, p.Name))
		}
		names = append(names, p.Name)
		if len(p.Dots) == 0 {
			errs = append(errs, fmt.Errorf("presets[%d]: %q lists no dots", i, p.Name))
		}
		for _, platform := range p.Platforms {
			if !slices.Contains(dot.OSes, platform) {
				errs = append(errs, fmt.Errorf("presets[%d]: unknown platform %q (use %s)", i, platform, strings.Join(dot.OSes, ", ")))
			}
		}
	}
	return errors.Join(errs...)
}

// Themes returns the names of the configured themes, in order.
func (c *Config) Themes() []string {
	var names []string
	for _, t := range c.data.Themes {
		names = append(names, t.Name)
	}
	return names
}

// Fallbacks maps each theme that has a fallback to it.
func (c *Config) Fallbacks() map[string]string {
	fallbacks := map[string]string{}
	for _, t := range c.data.Themes {
		if t.Fallback != "" {
			fallbacks[t.Name] = t.Fallback
		}
	}
	return fallbacks
}

// Dotfiles returns the configured dotfiles directory with a leading "~/" expanded, or "" if
// none is configured.
func (c *Config) Dotfiles() string {
	dir := c.data.Dotfiles
	if strings.HasPrefix(dir, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			dir = filepath.Join(home, dir[2:])
		}
	}
	return dir
}

// Fallback returns the host configured to stand in for host, or "".
func (c *Config) Fallback(host string) string {
	return c.data.Hosts[host].Fallback
}

// Presets returns the configured presets, in order.
func (c *Config) Presets() []*Preset {
	return c.data.Presets
}

// Preset returns the preset called name, or nil.
func (c *Config) Preset(name string) *Preset {
	for _, p := range c.data.Presets {
		if p.Name == name {
			return p
		}
	}
	return nil
}
