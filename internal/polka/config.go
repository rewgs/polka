package polka

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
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
		return nil, err
	}

	return &Config{
		Path: path,
		data: &d,
	}, nil
}

// configData represents the structure of the contents of the package.json file.
type configData struct {
	Presets []*Preset `json:"presets"`
}
