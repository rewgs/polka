package polka

import "fmt"

type Preset struct {
	Name string
	Apps []string // TODO: This should probably be Dots []*dot.Dot
}

// NewPreset returns the specified preset defined in polka.json as a Preset struct.
func NewPreset(config *Config, name string) (*Preset, error) {
	for key, value := range config.Data.Presets {
		if key == name {
			p := Preset{
				Name: name,
				Apps: value,
			}
			return &p, nil
		}
	}
	return nil, fmt.Errorf("could not get preset from polka.json: %s", name)
}

// NOTE: in progress
//
// Run iterates through all the apps specified by the preset, checks if they have a dot.json file,
// and if so, runs the setup script specified in dot.json.
// func (p *Preset) Run() error {
// 	var failed []string
//
// 	for _, app := range p.Apps {
// 	}
// }
