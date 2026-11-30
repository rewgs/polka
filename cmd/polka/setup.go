package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/rewgs/polka/internal/dot"
	"github.com/rewgs/polka/internal/hostdir"
	"github.com/rewgs/polka/internal/polka"
	"github.com/rewgs/polka/internal/setup"
	"github.com/rewgs/polka/internal/state"
	"github.com/urfave/cli/v3"
)

func setupFlags() []cli.Flag {
	return []cli.Flag{
		&cli.BoolFlag{
			Name:    "dry-run",
			Aliases: []string{"n"},
			Usage:   "show what would be done without doing it",
		},
		&cli.BoolFlag{
			Name:  "backup",
			Usage: "rename whatever is in the way of a link, instead of stopping",
		},
	}
}

func setupCommand() *cli.Command {
	return &cli.Command{
		Name:      "setup",
		Usage:     "set up dots: link their config, fetch their dependencies, run their setup scripts",
		ArgsUsage: "[dot...]",
		Description: "Sets up the named dots, a preset's (--preset), or all of them (--all). With none of those,\n" +
			"uses the preset called \"default\". Dots whose app isn't installed are skipped, unless named.\n" +
			"Shows the plan and asks before doing anything. Real files are never replaced or deleted.",
		Flags: append(setupFlags(),
			&cli.StringFlag{
				Name:    "preset",
				Aliases: []string{"p"},
				Usage:   "set up the dots in this preset (from polka's config)",
			},
			&cli.BoolFlag{
				Name:  "all",
				Usage: "set up every dot",
			},
			&cli.BoolFlag{
				Name:  "no-confirm",
				Usage: "don't ask before making changes",
			},
		),
		Action: func(ctx context.Context, c *cli.Command) error {
			s, err := newSetup(c)
			if err != nil {
				return err
			}
			given := 0
			for _, b := range []bool{c.NArg() > 0, c.String("preset") != "", c.Bool("all")} {
				if b {
					given++
				}
			}
			if given > 1 {
				return errors.New("use only one of dot names, --preset, and --all")
			}

			skipMissing := true
			var dots []dot.Loaded
			switch {
			case c.NArg() > 0:
				skipMissing = false
				dots, err = s.find(c.Args().Slice())
			case c.Bool("all"):
				dots = s.dots
			default:
				dots, err = s.preset(c.String("preset"))
			}
			if err != nil {
				return err
			}
			confirm := func() (bool, error) { return s.confirm() }
			if c.Bool("no-confirm") {
				confirm = nil
			} else if !c.Bool("dry-run") && !isTerminal(os.Stdin) {
				return errors.New("needs a terminal to ask before making changes; use --no-confirm to not ask")
			}
			return s.run(dots, skipMissing, confirm)
		},
	}
}

func dotCommand() *cli.Command {
	return &cli.Command{
		Name:   "dot",
		Usage:  "act on specific dots",
		Action: groupAction,
		Commands: []*cli.Command{
			{
				Name:        "setup",
				Usage:       "set up the named dots, without asking first",
				ArgsUsage:   "<dot...>",
				Description: "Like `polka setup <dot...>`, but doesn't ask for confirmation.",
				Flags:       setupFlags(),
				Action: func(ctx context.Context, c *cli.Command) error {
					if c.NArg() == 0 {
						return errors.New("usage: polka dot setup <dot...>")
					}
					s, err := newSetup(c)
					if err != nil {
						return err
					}
					dots, err := s.find(c.Args().Slice())
					if err != nil {
						return err
					}
					return s.run(dots, false, nil)
				},
			},
			{
				Name:      "new",
				Usage:     "create a new dot (not implemented yet)",
				ArgsUsage: "<name>",
				Action: func(ctx context.Context, c *cli.Command) error {
					return errors.New("`polka dot new` isn't implemented yet")
				},
			},
		},
	}
}

// setupRun is one run of setup.
type setupRun struct {
	env      setup.Env
	config   *polka.Config
	stateDir string
	hosts    state.Hosts
	dots     []dot.Loaded
	broken   []error
	dryRun   bool
	in       *bufio.Reader
	out      io.Writer
}

func newSetup(c *cli.Command) (*setupRun, error) {
	config, err := loadConfig(c)
	if err != nil {
		return nil, err
	}
	dotfiles, err := dotfilesDir(c.String("dotfiles"), config.Dotfiles())
	if err != nil {
		return nil, err
	}
	// Links need an absolute path to point at.
	if dotfiles, err = filepath.Abs(dotfiles); err != nil {
		return nil, err
	}
	stateDir, err := state.Dir()
	if err != nil {
		return nil, err
	}
	hosts, err := state.LoadHosts(stateDir)
	if err != nil {
		return nil, fmt.Errorf("loading saved host choices: %w", err)
	}
	host, err := hostname(c)
	if err != nil {
		return nil, err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	s := &setupRun{
		env: setup.Env{
			DotfilesDir:  dotfiles,
			Home:         home,
			GOOS:         runtime.GOOS,
			Hostname:     host,
			SavedHost:    hosts,
			HostFallback: config.Fallback(host),
			Backup:       c.Bool("backup"),
			BackupSuffix: ".polka-backup-" + time.Now().Format("20060102-150405"),
		},
		config:   config,
		stateDir: stateDir,
		hosts:    hosts,
		dryRun:   c.Bool("dry-run"),
		in:       bufio.NewReader(os.Stdin),
		out:      c.Root().Writer,
	}
	if isTerminal(os.Stdin) && !s.dryRun && !c.Bool("no-confirm") {
		s.env.Prompter = hostdir.NewTerminalPrompter(s.in, s.out)
	}
	s.dots, s.broken = dot.Discover(dotfiles)
	return s, nil
}

// find returns the dots with the given names (or directory names).
func (s *setupRun) find(names []string) ([]dot.Loaded, error) {
	var found []dot.Loaded
	seen := map[string]bool{}
	for _, name := range names {
		ok := false
		for _, d := range s.dots {
			if d.Config.Name == name || filepath.Base(d.Root) == name {
				ok = true
				if !seen[d.Root] {
					seen[d.Root] = true
					found = append(found, d)
				}
			}
		}
		if !ok {
			err := fmt.Errorf("no dot named %q in %s", name, s.env.DotfilesDir)
			for _, b := range s.broken {
				if strings.Contains(b.Error(), filepath.Join(s.env.DotfilesDir, name, "dot.json")) {
					err = b
				}
			}
			return nil, err
		}
	}
	return found, nil
}

// preset returns the dots in the preset called name, or the default one if name is "".
func (s *setupRun) preset(name string) ([]dot.Loaded, error) {
	p := s.config.Preset(name)
	if name == "" {
		p = s.config.Preset("default")
		if p == nil || !p.For(s.env.GOOS) {
			s.options()
			return nil, fmt.Errorf("nothing selected: no \"default\" preset for %s in polka's config", s.env.GOOS)
		}
	}
	if p == nil {
		s.options()
		return nil, fmt.Errorf("no preset named %q in polka's config", name)
	}
	if !p.For(s.env.GOOS) {
		return nil, fmt.Errorf("preset %q isn't for %s", p.Name, s.env.GOOS)
	}
	return s.find(p.Dots)
}

// options lists what can be set up.
func (s *setupRun) options() {
	var names []string
	for _, d := range s.dots {
		names = append(names, d.Config.Name)
	}
	fmt.Fprintf(s.out, "Dots:    %s\n", strings.Join(names, ", "))
	names = nil
	for _, p := range s.config.Presets() {
		if p.For(s.env.GOOS) {
			names = append(names, p.Name)
		}
	}
	if len(names) == 0 {
		names = []string{"(none)"}
	}
	fmt.Fprintf(s.out, "Presets: %s\n", strings.Join(names, ", "))
	fmt.Fprintln(s.out, "Use `polka setup <dot...>`, `polka setup --preset <name>`, or `polka setup --all`.")
}

func (s *setupRun) confirm() (bool, error) {
	fmt.Fprint(s.out, "\nProceed? [y/N] ")
	answer, err := s.in.ReadString('\n')
	if err != nil && answer == "" {
		return false, errors.New("no answer: input ended")
	}
	switch strings.ToLower(strings.TrimSpace(answer)) {
	case "y", "yes":
		return true, nil
	}
	return false, nil
}

// run plans, shows, confirms (if confirm isn't nil), and executes the setup of dots. One dot's
// failure doesn't stop the others.
func (s *setupRun) run(dots []dot.Loaded, skipMissing bool, confirm func() (bool, error)) error {
	for _, err := range s.broken {
		fmt.Fprintf(s.out, "warning: skipping %v\n", err)
	}
	failed := 0
	var plans []*setup.Plan
	for _, d := range dots {
		name := d.Config.Name
		if skipMissing && !installed(d) {
			fmt.Fprintf(s.out, "%s: skipped (not installed)\n", name)
			continue
		}
		p, err := setup.NewPlan(d, s.env)
		switch {
		case errors.Is(err, setup.ErrNothing):
			fmt.Fprintf(s.out, "%s: skipped (%v)\n", name, err)
			continue
		case errors.Is(err, hostdir.ErrNotFound):
			fmt.Fprintf(s.out, "%s: error: %v; run interactively to choose another host's, or set a fallback in polka's config\n", name, err)
			failed++
			continue
		case err != nil:
			fmt.Fprintf(s.out, "%s: error: %v\n", name, err)
			failed++
			continue
		}

		header := name
		if p.Choice.Host != "" && p.Choice.Host != s.env.Hostname {
			header += fmt.Sprintf(" (using %s's config)", p.Choice.Host)
		}
		for _, note := range p.Notes {
			fmt.Fprintf(s.out, "%s: note: %s\n", name, note)
		}
		pending := p.Pending()
		if len(pending) == 0 {
			fmt.Fprintf(s.out, "%s: already set up\n", header)
			s.saveChoice(p)
			continue
		}
		fmt.Fprintf(s.out, "%s:\n", header)
		for _, step := range pending {
			fmt.Fprintf(s.out, "    %s\n", step.Describe(s.env.Home))
		}
		if len(p.Conflicts()) > 0 {
			fmt.Fprintf(s.out, "    not setting up %s: move what's in the way, or use --backup\n", name)
			failed++
			continue
		}
		plans = append(plans, p)
	}

	if len(plans) > 0 && !s.dryRun {
		proceed := true
		if confirm != nil {
			var err error
			if proceed, err = confirm(); err != nil {
				return err
			}
		}
		if !proceed {
			return errors.New("cancelled; nothing was changed")
		}
		for _, p := range plans {
			if err := p.Execute(s.env, s.out); err != nil {
				fmt.Fprintf(s.out, "%s: error: %v\n", p.Dot.Config.Name, err)
				failed++
				continue
			}
			s.saveChoice(p)
			fmt.Fprintf(s.out, "%s: set up\n", p.Dot.Config.Name)
		}
		if current, err := state.CurrentTheme(s.stateDir); err == nil && current == "" && len(s.config.Themes()) > 0 {
			fmt.Fprintln(s.out, "\nNo theme has been applied on this machine yet: run `polka theme set <theme>`.")
		}
	}
	if failed > 0 {
		return fmt.Errorf("%d dot(s) weren't set up (see above)", failed)
	}
	return nil
}

// saveChoice remembers a host config the user just chose to use as-is.
func (s *setupRun) saveChoice(p *setup.Plan) {
	if s.dryRun || !p.Choice.Asked || p.Choice.CopyFrom != "" {
		return
	}
	s.hosts[p.Dot.Config.Name] = p.Choice.Host
	if err := s.hosts.Save(s.stateDir); err != nil {
		fmt.Fprintf(s.out, "%s: warning: couldn't save the host choice: %v\n", p.Dot.Config.Name, err)
	}
}

func installed(d dot.Loaded) bool {
	exe := d.Config.Exe
	if exe == "" {
		exe = d.Config.Name
	}
	_, err := exec.LookPath(exe)
	return err == nil
}
