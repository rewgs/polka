package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/rewgs/polka/internal/hostdir"
	"github.com/rewgs/polka/internal/polka"
	"github.com/rewgs/polka/internal/state"
	"github.com/rewgs/polka/internal/theme"
	"github.com/urfave/cli/v3"
)

// applyFlags are shared by the theme subcommands that apply a theme.
func applyFlags() []cli.Flag {
	return []cli.Flag{
		&cli.BoolFlag{
			Name:    "dry-run",
			Aliases: []string{"n"},
			Usage:   "show what would change without changing anything",
		},
		&cli.BoolFlag{
			Name:  "no-reload",
			Usage: "update theme files without telling running applications",
		},
		&cli.StringSliceFlag{
			Name:  "only",
			Usage: "only apply to these dots (by name or directory, comma-separated); doesn't change the current theme",
		},
	}
}

func themeCommand() *cli.Command {
	return &cli.Command{
		Name:  "theme",
		Usage: "show or switch the theme of every themable dot",
		Description: "Each themable dot's dot.json has a \"theme\" section describing its theme files and how to\n" +
			"reload the application. With no subcommand, prints the current theme.",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:  "dotfiles",
				Usage: "dotfiles directory (default: $DOTFILES, else ~/dotfiles)",
			},
			&cli.StringFlag{
				Name:  "host",
				Usage: "act as this host (default: this machine's hostname); e.g. to dry-run another host's config",
			},
		},
		Action: func(ctx context.Context, c *cli.Command) error {
			dir, err := state.Dir()
			if err != nil {
				return err
			}
			current, err := state.CurrentTheme(dir)
			if err != nil {
				return err
			}
			if current == "" {
				return errors.New("no theme applied yet; see `polka theme list` and `polka theme set`")
			}
			fmt.Fprintln(c.Root().Writer, current)
			return nil
		},
		Commands: []*cli.Command{
			{
				Name:  "list",
				Usage: "list available themes and the dots that have them",
				Action: func(ctx context.Context, c *cli.Command) error {
					s, err := newSwitcher(c)
					if err != nil {
						return err
					}
					names, support, err := s.Themes()
					if err != nil {
						return err
					}
					current, _ := state.CurrentTheme(s.StateDir)
					for _, name := range names {
						marker := "  "
						if name == current {
							marker = "* "
						}
						var dots []string
						for _, sup := range support[name] {
							dots = append(dots, sup.String())
						}
						fmt.Fprintf(s.Out, "%s%s (%s)\n", marker, name, strings.Join(dots, ", "))
					}
					return nil
				},
			},
			{
				Name:      "set",
				Usage:     "apply a theme",
				ArgsUsage: "<theme>",
				Flags:     applyFlags(),
				Action: func(ctx context.Context, c *cli.Command) error {
					if c.NArg() != 1 {
						return errors.New("usage: polka theme set <theme>")
					}
					s, err := newSwitcher(c)
					if err != nil {
						return err
					}
					name := c.Args().First()
					names, _, err := s.Themes()
					if err != nil {
						return err
					}
					if !slices.Contains(names, name) {
						return fmt.Errorf("unknown theme %q; available: %s", name, strings.Join(names, ", "))
					}
					return s.Apply(name)
				},
			},
			{
				Name:  "toggle",
				Usage: "apply the next theme (in `polka theme list` order, skipping themes that are only fallbacks)",
				Flags: applyFlags(),
				Action: func(ctx context.Context, c *cli.Command) error {
					s, err := newSwitcher(c)
					if err != nil {
						return err
					}
					all, _, err := s.Themes()
					if err != nil {
						return err
					}
					names := s.ToggleOrder(all)
					if len(names) == 0 {
						return errors.New("no themes available")
					}
					current, err := state.CurrentTheme(s.StateDir)
					if err != nil {
						return err
					}
					next := names[(slices.Index(names, current)+1)%len(names)]
					return s.Apply(next)
				},
			},
			{
				Name:  "apply",
				Usage: "re-apply the current theme (e.g. after adding an override, or on a new machine)",
				Flags: applyFlags(),
				Action: func(ctx context.Context, c *cli.Command) error {
					s, err := newSwitcher(c)
					if err != nil {
						return err
					}
					current, err := state.CurrentTheme(s.StateDir)
					if err != nil {
						return err
					}
					if current == "" {
						return errors.New("no theme applied yet; use `polka theme set <theme>`")
					}
					return s.Apply(current)
				},
			},
		},
	}
}

func newSwitcher(c *cli.Command) (*theme.Switcher, error) {
	dotfiles, err := dotfilesDir(c.String("dotfiles"))
	if err != nil {
		return nil, err
	}
	stateDir, err := state.Dir()
	if err != nil {
		return nil, err
	}
	hostname := c.String("host")
	if hostname == "" {
		if hostname, err = hostdir.Current(); err != nil {
			return nil, err
		}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	fallbacks := map[string]string{}
	configPath := filepath.Join(dotfiles, "polka.json")
	if _, err := os.Stat(configPath); err == nil {
		config, err := polka.NewConfig(configPath)
		if err != nil {
			return nil, err
		}
		if fallbacks, err = config.Fallbacks(); err != nil {
			return nil, err
		}
	}

	s := &theme.Switcher{
		DotfilesDir: dotfiles,
		Fallbacks:   fallbacks,
		StateDir:    stateDir,
		Hostname:    hostname,
		Home:        home,
		Only:        splitOnly(c.StringSlice("only")),
		DryRun:      c.Bool("dry-run"),
		NoReload:    c.Bool("no-reload"),
		Out:         c.Root().Writer,
	}
	// Only ask which host config to use when someone can answer (not from a keybind, etc.).
	if isTerminal(os.Stdin) {
		s.Prompter = hostdir.NewTerminalPrompter(os.Stdin, c.Root().ErrWriter)
	}
	return s, nil
}

// splitOnly accepts both --only a --only b and --only a,b.
func splitOnly(values []string) []string {
	var out []string
	for _, v := range values {
		for _, part := range strings.Split(v, ",") {
			if part = strings.TrimSpace(part); part != "" {
				out = append(out, part)
			}
		}
	}
	return out
}

func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
