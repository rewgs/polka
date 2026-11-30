package hostdir

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
)

// Choice is the host directory a Dot uses on this machine.
type Choice struct {
	// Host is the name of the directory.
	Host string
	// CopyFrom is the name of the directory to copy to Host first, or "" if Host exists. Choose
	// never copies anything itself.
	CopyFrom string
	// Asked is true if the choice was just made by the user, so it's worth saving.
	Asked bool
}

// Choose decides which directory in hostsDir to use for host:
//
//  1. host's own directory.
//  2. saved, an earlier answer to step 4, if it still exists.
//  3. fallback, the host configured to stand in for this one, if it has a directory.
//  4. Otherwise, whatever p answers. A nil p means don't ask: the error is ErrNotFound.
func Choose(hostsDir, host, saved, fallback string, p Prompter) (Choice, error) {
	for _, name := range []string{host, saved, fallback} {
		if name == "" {
			continue
		}
		if _, err := Find(hostsDir, name); err == nil {
			return Choice{Host: name}, nil
		}
	}
	if p == nil {
		return Choice{}, fmt.Errorf("%w %q in %s", ErrNotFound, host, hostsDir)
	}

	candidates, err := List(hostsDir)
	if err != nil {
		return Choice{}, err
	}
	if len(candidates) == 0 {
		return Choice{}, fmt.Errorf("no host configs in %s to base %q on", hostsDir, host)
	}
	base, err := p.ChooseBase(host, candidates)
	if err != nil {
		return Choice{}, err
	}
	if !slices.Contains(candidates, base) {
		return Choice{}, fmt.Errorf("invalid choice %q: not one of %s", base, strings.Join(candidates, ", "))
	}
	action, err := p.ChooseAction(base, host)
	if err != nil {
		return Choice{}, err
	}
	switch action {
	case Use:
		return Choice{Host: base, Asked: true}, nil
	case Copy:
		return Choice{Host: host, CopyFrom: base, Asked: true}, nil
	}
	return Choice{}, errors.New("unknown action")
}

// Path returns the directory to read the host's config from right now: CopyFrom's, if it hasn't
// been copied yet.
func (c Choice) Path(hostsDir string) string {
	if c.CopyFrom != "" {
		return filepath.Join(hostsDir, c.CopyFrom)
	}
	return filepath.Join(hostsDir, c.Host)
}
