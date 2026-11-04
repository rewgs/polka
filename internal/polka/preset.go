package polka

import (
	"fmt"

	"github.com/rewgs/polka/internal/dot"
)

type Preset struct {
	Name string
	Dots []*dot.Dot
}

// NewPreset returns the specified preset defined in polka.json as a Preset struct.
func NewPreset(config *Config, name string) (*Preset, error) {
	for key, value := range config.Data.Presets {
		if key == name {
			var dots []*dot.Dot
			for _, name := range value {
				dot, err := dot.NewDot(name, config.Path) // Should this be the parent of config.Path instead of config.Path itself?
				if err != nil {
					// NOTE: This might not be the right move here.
					return nil, err
				}
				dots = append(dots, dot)
			}

			if len(dots) == 0 {
				return nil, fmt.Errorf("preset contains no dots: %s\n", name)
			}

			p := Preset{
				Name: name,
				Dots: dots,
			}
			return &p, nil
		}
	}
	return nil, fmt.Errorf("could not get preset from polka.json: %s", name)
}

// Run iterates through all the apps specified by the preset, checks if they have a dot.json file,
// and if so, runs the setup script specified in dot.json.
func (p *Preset) Run() error {
	for _, dot := range p.Dots {
		err := dot.Setup()
		return err
	}
	return nil
}
