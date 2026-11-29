package polka

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
)

// Config represents Polka's polka.json config file.
type Config struct {
	Path string
	data *configData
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
	if _, err := c.Fallbacks(); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return c, nil
}

// Fallbacks returns each theme's fallback: the theme to use for a dot that doesn't have it.
// Chains are allowed (a -> b -> c); loops are an error.
func (c *Config) Fallbacks() (map[string]string, error) {
	fallbacks := map[string]string{}
	var errs []error
	for name, theme := range c.data.Themes {
		if theme.Fallback == "" {
			continue
		}
		if theme.Fallback == name {
			errs = append(errs, fmt.Errorf("themes.%s.fallback: falls back to itself", name))
			continue
		}
		fallbacks[name] = theme.Fallback
	}
	for name := range fallbacks {
		seen := []string{name}
		for next, ok := fallbacks[name]; ok; next, ok = fallbacks[next] {
			if slices.Contains(seen, next) {
				errs = append(errs, fmt.Errorf("themes.%s.fallback: loop: %s -> %s",
					name, strings.Join(seen, " -> "), next))
				break
			}
			seen = append(seen, next)
		}
	}
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	return fallbacks, nil
}

// configData represents the structure of the contents of the polka.json file.
type configData struct {
	Presets []*Preset `json:"presets"`

	// Themes holds settings for themes that apply across dots, keyed by theme name.
	Themes map[string]themeConfig `json:"themes,omitempty"`
}

// themeConfig is one entry of polka.json's "themes".
//
//	"themes": {"gruvbox-material": {"fallback": "gruvbox"}}
type themeConfig struct {
	// Fallback is the theme to use for a dot that doesn't have this one.
	Fallback string `json:"fallback,omitempty"`
}
