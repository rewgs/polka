package polka

import "slices"

// Preset is a named group of dots to set up together.
type Preset struct {
	Name string `json:"name"`

	// Platforms are the operating systems the preset is for (runtime.GOOS values). Empty means
	// all of them.
	Platforms []string `json:"platforms,omitempty"`

	// Dots are the dots to set up, by name or directory.
	Dots []string `json:"dots"`
}

// For reports whether the preset is for goos.
func (p *Preset) For(goos string) bool {
	return len(p.Platforms) == 0 || slices.Contains(p.Platforms, goos)
}
