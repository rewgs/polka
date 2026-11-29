package polka

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Config represents polka's own config file, ~/.config/polka/config.json (see DefaultConfigPath).
// It's meant to live in your dotfiles like any other app's config, as a "polka" dot.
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
}

// Theme is one entry of the config's "themes" list.
type Theme struct {
	Name string `json:"name"`

	// Fallback is the theme to use for a dot that doesn't have this one. It needn't be listed
	// itself: a theme that's only a fallback (e.g. "gruvbox", for apps without
	// "gruvbox-material") isn't offered on its own. Chains are allowed; loops aren't.
	Fallback string `json:"fallback,omitempty"`
}

// DefaultConfigPath returns $XDG_CONFIG_HOME/polka/config.json, or ~/.config/polka/config.json.
func DefaultConfigPath() (string, error) {
	if dir := os.Getenv("XDG_CONFIG_HOME"); dir != "" {
		return filepath.Join(dir, "polka", "config.json"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "polka", "config.json"), nil
}

// NewConfig reads and validates the config file at path.
func NewConfig(path string) (*Config, error) {
	contents, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var d configData
	if err := json.Unmarshal(contents, &d); err != nil {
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

func (c *Config) Presets() ([]*Preset, error) {
	if len(c.data.Presets) == 0 {
		return nil, fmt.Errorf("config contains no presets: %s\n", c.Path)
	}
	return c.data.Presets, nil
}

func (c *Config) PrintPresets() {
	presets, err := c.Presets()
	if err != nil {
		log.Fatal(err)
	}
	for _, preset := range presets {
		preset.Print()
	}
}
