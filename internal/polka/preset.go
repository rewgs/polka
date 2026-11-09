package polka

import (
	"fmt"
	// "log"
	"strings"
	// "github.com/rewgs/polka/internal/dot"
)

type Preset struct {
	Name      string   `json:"name"`
	Platforms []string `json:"platforms"`
	Apps      []string `json:"apps"`
}

func (p *Preset) Print() {
	fmt.Printf("preset name: %s\n", p.Name)
	fmt.Printf("platforms: %s\n", strings.Join(p.Platforms, " "))
	fmt.Printf("apps: %s\n", strings.Join(p.Apps, " "))
}

// TODO: I don't think I want to have to provide a root argument here. Rethink this.
//
// func (p *Preset) Dots() ([]*dot.Dot, error) {
// 	var dots []*dot.Dot
// 	if len(p.apps) == 0 {
// 		return nil, fmt.Errorf("preset contains no apps: %s\n", p.Name)
// 	}
// 	for _, app := range p.apps {
// 		d, err := dot.NewDot(app, )
// 	}
// }

// Run iterates through all the apps specified by the preset, checks if they have a dot.json file,
// and if so, runs the setup script specified in dot.json.
// func (p *Preset) Run() error {
// 	for _, dot := range p.Dots {
// 		err := dot.Setup()
// 		return err
// 	}
// 	return nil
// }
