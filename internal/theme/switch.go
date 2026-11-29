package theme

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"

	"github.com/rewgs/polka/internal/dot"
	"github.com/rewgs/polka/internal/hostdir"
	"github.com/rewgs/polka/internal/state"
)

// Switcher applies a theme to every themable Dot in a dotfiles directory.
type Switcher struct {
	DotfilesDir string
	StateDir    string
	Hostname    string
	Home        string

	// Prompter asks which host config to use when a Dot has none for Hostname and no choice
	// has been saved. Nil means never ask: the host layer is skipped instead.
	Prompter hostdir.Prompter

	// Fallbacks maps a theme to the theme to use for Dots that don't have it (from
	// polka.json). Chains are followed; they must not loop.
	Fallbacks map[string]string

	// Only limits the switch to these Dots (by name or directory name). Empty means all.
	Only []string

	DryRun   bool
	NoReload bool

	Out io.Writer

	// LookPath finds an application's executable; Dots whose executable isn't found are
	// skipped. Defaults to exec.LookPath.
	LookPath func(file string) (string, error)
}

// Support is a Dot that a theme applies to.
type Support struct {
	Dot string
	// Via is the fallback theme the Dot uses instead, or "" if it has the theme itself.
	Via string
}

func (s Support) String() string {
	if s.Via != "" {
		return s.Dot + " via " + s.Via
	}
	return s.Dot
}

// Themes returns every theme that applies to at least one Dot (themes Dots have, in the order
// first seen, then themes only reachable through a fallback), and for each, the Dots it
// applies to.
func (s *Switcher) Themes() ([]string, map[string][]Support, error) {
	dots, err := s.dots()
	if err != nil {
		return nil, nil, err
	}
	var names []string
	for _, d := range dots {
		for _, name := range d.Config.Theme.Themes {
			if !slices.Contains(names, name) {
				names = append(names, name)
			}
		}
	}
	var extra []string
	for name := range s.Fallbacks {
		if !slices.Contains(names, name) {
			extra = append(extra, name)
		}
	}
	slices.Sort(extra)
	names = append(names, extra...)

	support := map[string][]Support{}
	var applicable []string
	for _, name := range names {
		for _, d := range dots {
			if resolved := s.resolve(d, name); resolved != "" {
				via := ""
				if resolved != name {
					via = resolved
				}
				support[name] = append(support[name], Support{Dot: d.Config.Name, Via: via})
			}
		}
		if len(support[name]) > 0 {
			applicable = append(applicable, name)
		}
	}
	return applicable, support, nil
}

// ToggleOrder returns the themes `toggle` cycles through: every theme in names except those
// that are another theme's fallback, since those are stand-ins (often for a few Dots only)
// rather than themes of their own.
func (s *Switcher) ToggleOrder(names []string) []string {
	var order []string
	for _, name := range names {
		isFallback := false
		for _, fallback := range s.Fallbacks {
			if fallback == name {
				isFallback = true
			}
		}
		if !isFallback {
			order = append(order, name)
		}
	}
	return order
}

// resolve returns the theme d uses for theme: theme itself if d has it, else the first theme
// along theme's fallback chain that d has, else "".
func (s *Switcher) resolve(d dot.Loaded, theme string) string {
	for range len(s.Fallbacks) + 1 { // bounded, in case of a loop
		if slices.Contains(d.Config.Theme.Themes, theme) {
			return theme
		}
		next, ok := s.Fallbacks[theme]
		if !ok {
			return ""
		}
		theme = next
	}
	return ""
}

// Apply applies theme to every selected Dot that has it, then records it as the current
// theme (unless Only was set, or this is a dry run). It keeps going past failures and returns
// them together; failed reloads are reported but don't count as failures.
func (s *Switcher) Apply(theme string) error {
	dots, err := s.dots()
	if err != nil {
		return err
	}
	if len(dots) == 0 {
		return fmt.Errorf("no themable dots found in %s", s.DotfilesDir)
	}

	hosts, err := state.LoadHosts(s.StateDir)
	if err != nil {
		return fmt.Errorf("loading saved host choices: %w", err)
	}
	hostsChanged := false

	emptyFile := filepath.Join(state.ThemeDir(s.StateDir), "empty")
	if !s.DryRun {
		if emptyFile, err = state.EmptyFile(s.StateDir); err != nil {
			return err
		}
	}

	var failures []error
	applied := 0
	for _, d := range dots {
		if !s.installed(d) {
			fmt.Fprintf(s.Out, "%s: skipped (not installed)\n", d.Config.Name)
			continue
		}

		host, changed, err := s.hostFor(d, hosts)
		if err != nil {
			failures = append(failures, fmt.Errorf("%s: %w", d.Config.Name, err))
			fmt.Fprintf(s.Out, "%s: error: %v\n", d.Config.Name, err)
			continue
		}
		hostsChanged = hostsChanged || changed

		resolved := s.resolve(d, theme)
		if resolved == "" {
			fmt.Fprintf(s.Out, "%s: skipped (no %s theme)\n", d.Config.Name, theme)
			continue
		}
		label := d.Config.Name
		if resolved != theme {
			label = fmt.Sprintf("%s (%s, standing in for %s)", d.Config.Name, resolved, theme)
		}

		plan, err := NewPlan(d, Context{Theme: resolved, Host: host, EmptyFile: emptyFile, Home: s.Home})
		if err != nil {
			failures = append(failures, err)
			fmt.Fprintf(s.Out, "error: %v\n", err)
			continue
		}

		if s.DryRun {
			fmt.Fprintf(s.Out, "%s:\n", label)
			for _, a := range plan.Actions {
				fmt.Fprintf(s.Out, "    %s\n", a.Describe())
			}
			if plan.Reload != nil && !s.NoReload {
				fmt.Fprintf(s.Out, "    %s\n", plan.Reload.Describe())
			}
			continue
		}

		err = plan.Execute(s.NoReload)
		var reloadErr *ReloadError
		switch {
		case errors.As(err, &reloadErr):
			applied++
			fmt.Fprintf(s.Out, "%s: applied, but %v\n", label, reloadErr.Err)
		case err != nil:
			failures = append(failures, err)
			fmt.Fprintf(s.Out, "error: %v\n", err)
		default:
			applied++
			fmt.Fprintf(s.Out, "%s: applied\n", label)
		}
	}

	if !s.DryRun {
		if hostsChanged {
			if err := hosts.Save(s.StateDir); err != nil {
				failures = append(failures, fmt.Errorf("saving host choices: %w", err))
			}
		}
		if applied > 0 && len(s.Only) == 0 {
			if err := state.SetCurrentTheme(s.StateDir, theme); err != nil {
				failures = append(failures, fmt.Errorf("saving current theme: %w", err))
			}
		}
	}

	if len(failures) > 0 {
		return fmt.Errorf("%d dot(s) failed:\n%w", len(failures), errors.Join(failures...))
	}
	return nil
}

// dots returns the themable Dots, filtered by Only. Dots that fail to load are reported as
// warnings, not errors, so one broken dot.json doesn't block every theme switch.
func (s *Switcher) dots() ([]dot.Loaded, error) {
	all, errs := dot.Discover(s.DotfilesDir)
	for _, err := range errs {
		fmt.Fprintf(s.Out, "warning: skipping %v\n", err)
	}

	var dots []dot.Loaded
	for _, d := range all {
		if d.Config.Theme == nil {
			continue
		}
		if len(s.Only) > 0 && !slices.Contains(s.Only, d.Config.Name) && !slices.Contains(s.Only, filepath.Base(d.Root)) {
			continue
		}
		dots = append(dots, d)
	}
	for _, name := range s.Only {
		if !slices.ContainsFunc(dots, func(d dot.Loaded) bool {
			return d.Config.Name == name || filepath.Base(d.Root) == name
		}) {
			return nil, fmt.Errorf("no themable dot named %q", name)
		}
	}
	return dots, nil
}

// installed reports whether d's application is installed: its exe (or, without one, its name)
// is on PATH. Uses s.LookPath if set, so tests don't depend on what's installed.
func (s *Switcher) installed(d dot.Loaded) bool {
	exe := d.Config.Exe
	if exe == "" {
		exe = d.Config.Name
	}
	lookPath := s.LookPath
	if lookPath == nil {
		lookPath = exec.LookPath
	}
	_, err := lookPath(exe)
	return err == nil
}

// hostFor returns what {host} expands to for d, and whether it changed the saved host
// choices:
//
//  1. Dots without per-host configs: this machine's hostname.
//  2. This machine's own host config, if it has one.
//  3. A previously saved choice of another host's config, if that config still exists.
//  4. Otherwise ask (unless there's no Prompter, or this is a dry run), and save the answer.
//  5. If not asking, "": the host layer is skipped.
func (s *Switcher) hostFor(d dot.Loaded, hosts state.Hosts) (string, bool, error) {
	if d.Config.Hosts == "" {
		return s.Hostname, false, nil
	}
	hostsDir := filepath.Join(d.Root, d.Config.Hosts)
	if _, err := hostdir.Find(hostsDir, s.Hostname); err == nil {
		return s.Hostname, false, nil
	}
	if saved, ok := hosts[d.Config.Name]; ok {
		if info, err := os.Stat(filepath.Join(hostsDir, saved)); err == nil && info.IsDir() {
			return saved, false, nil
		}
		fmt.Fprintf(s.Out, "%s: saved host config %q no longer exists\n", d.Config.Name, saved)
	}
	if s.Prompter == nil || s.DryRun {
		fmt.Fprintf(s.Out, "%s: no host config for %q; skipping its host layer (run interactively to choose one)\n",
			d.Config.Name, s.Hostname)
		return "", false, nil
	}

	fmt.Fprintf(s.Out, "%s: ", d.Config.Name)
	result, err := hostdir.Resolve(hostsDir, s.Hostname, s.Prompter)
	if err != nil {
		return "", false, err
	}
	if result.Host == s.Hostname {
		// Copied: this host now has its own config, so there's nothing to remember.
		delete(hosts, d.Config.Name)
	} else {
		hosts[d.Config.Name] = result.Host
	}
	return result.Host, true, nil
}
