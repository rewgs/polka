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
				Name:  "config",
				Usage: "polka's config file (default: ~/.config/polka/config.json)",
			},
			&cli.StringFlag{
				Name:  "dotfiles",
				Usage: "dotfiles directory (default: $DOTFILES, else the config's \"dotfiles\", else ~/dotfiles)",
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
				Usage: "apply the next theme (in the order polka's config lists them)",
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
					names := all
					if len(names) == 0 {
						return errors.New("no themes available")
					}
					current, err := state.CurrentTheme(s.StateDir)
					if err != nil {
						return err
					}
					return s.Apply(nextTheme(names, current))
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
			{
				Name:  "menu",
				Usage: "pick a theme from a menu (fuzzel, rofi, ...) and apply it",
				Description: "Shows the themes (and \"toggle\") in a dmenu-style menu: a command that reads items on\n" +
					"stdin and prints the chosen one. Dismissing the menu does nothing. Errors are shown with\n" +
					"notify-send when available, since this usually runs from a launcher with no terminal.",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:  "menu",
						Value: theme.DefaultMenuCommand,
						Usage: "the dmenu-style command to show the menu with (run with sh)",
					},
				},
				Action: func(ctx context.Context, c *cli.Command) error {
					err := runMenu(c)
					if err != nil {
						theme.Notify("polka theme", err.Error())
					}
					return err
				},
			},
			{
				Name:  "desktop",
				Usage: "write an app launcher entry (.desktop file) that opens `polka theme menu`",
				Description: "Writes one entry, named <word> (default \"theme\"): type it in a launcher like fuzzel,\n" +
					"press enter, and pick a theme from the menu. Themes are read when the menu opens, so\n" +
					"there's nothing to re-run after adding one. `make install` runs this.",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:  "word",
						Value: "theme",
						Usage: "the entry's name: what you type in the launcher",
					},
					&cli.StringFlag{
						Name:  "menu",
						Value: theme.DefaultMenuCommand,
						Usage: "the dmenu-style command the entry's menu uses",
					},
					&cli.StringFlag{
						Name:  "dir",
						Usage: "where to write the entry (default: $XDG_DATA_HOME/applications, else ~/.local/share/applications)",
					},
					&cli.BoolFlag{
						Name:  "remove",
						Usage: "remove polka's entries instead of writing one",
					},
					&cli.BoolFlag{
						Name:    "dry-run",
						Aliases: []string{"n"},
						Usage:   "print the entry instead of writing it",
					},
				},
				Action: func(ctx context.Context, c *cli.Command) error {
					s, err := newSwitcher(c)
					if err != nil {
						return err
					}
					dir := c.String("dir")
					if dir == "" {
						dir = theme.DefaultDesktopDir(s.Home)
					}
					if c.Bool("remove") {
						if c.Bool("dry-run") {
							fmt.Fprintf(s.Out, "would remove polka's entries from %s\n", dir)
							return nil
						}
						return theme.RemoveDesktopEntries(dir)
					}

					exe, err := os.Executable()
					if err != nil {
						return err
					}
					if exe, err = filepath.Abs(exe); err != nil {
						return err
					}
					dotfiles, err := filepath.Abs(s.DotfilesDir)
					if err != nil {
						return err
					}
					entry := theme.NewDesktopEntry(theme.DesktopOptions{
						Word:        c.String("word"),
						Exe:         exe,
						DotfilesDir: dotfiles,
						Menu:        c.String("menu"),
					})

					if c.Bool("dry-run") {
						fmt.Fprintf(s.Out, "# %s\n%s", filepath.Join(dir, entry.File), entry.Contents)
						return nil
					}
					written, err := theme.WriteDesktopEntries(dir, []theme.DesktopEntry{entry})
					for _, path := range written {
						fmt.Fprintf(s.Out, "wrote %s\n", path)
					}
					return err
				},
			},
		},
	}
}

// nextTheme returns the theme after current in names, wrapping around (the first one if
// current isn't in names). names must not be empty.
func nextTheme(names []string, current string) string {
	return names[(slices.Index(names, current)+1)%len(names)]
}

// runMenu shows the theme menu and applies the choice.
func runMenu(c *cli.Command) error {
	s, err := newSwitcher(c)
	if err != nil {
		return err
	}
	all, _, err := s.Themes()
	if err != nil {
		return err
	}
	current, err := state.CurrentTheme(s.StateDir)
	if err != nil {
		return err
	}
	names := all

	choice, err := theme.RunMenu(c.String("menu"), theme.MenuItems(names, current))
	if err != nil {
		return fmt.Errorf("menu: %w", err)
	}
	switch name := theme.ParseChoice(choice); {
	case name == "":
		return nil // dismissed
	case name == theme.ToggleItem:
		if len(names) == 0 {
			return errors.New("no themes available")
		}
		return s.Apply(nextTheme(names, current))
	case slices.Contains(all, name):
		return s.Apply(name)
	default:
		return fmt.Errorf("unknown theme %q", name)
	}
}

// loadConfig loads polka's config: --config, else ~/.config/polka/config.json.
func loadConfig(c *cli.Command) (*polka.Config, error) {
	path := c.String("config")
	if path == "" {
		var err error
		if path, err = polka.DefaultConfigPath(); err != nil {
			return nil, err
		}
	}
	config, err := polka.NewConfig(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("no polka config at %s: list your themes there (see polka's README)", path)
	}
	if err != nil {
		return nil, err
	}
	if len(config.Themes()) == 0 {
		return nil, fmt.Errorf("%s: no themes listed under \"themes\"", path)
	}
	return config, nil
}

func newSwitcher(c *cli.Command) (*theme.Switcher, error) {
	config, err := loadConfig(c)
	if err != nil {
		return nil, err
	}
	dotfiles, err := dotfilesDir(c.String("dotfiles"), config.Dotfiles())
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

	s := &theme.Switcher{
		DotfilesDir: dotfiles,
		Available:   config.Themes(),
		Fallbacks:   config.Fallbacks(),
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
