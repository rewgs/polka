package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/urfave/cli/v3"

	"github.com/rewgs/polka/internal/hostdir"
	"github.com/rewgs/polka/internal/polka"
)

func main() {
	if err := rootCommand().Run(context.Background(), os.Args); err != nil {
		fmt.Fprintln(os.Stderr, "polka:", err)
		os.Exit(1)
	}
}

func rootCommand() *cli.Command {
	return &cli.Command{
		Name:   "polka",
		Usage:  "manage dotfiles that are split by app and by machine",
		Action: groupAction,
		// Errors are returned to main, not printed and exited on by the library.
		ExitErrHandler: func(context.Context, *cli.Command, error) {},
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:  "config",
				Usage: "polka's config file (default: ~/.config/polka.json)",
			},
			&cli.StringFlag{
				Name:  "dotfiles",
				Usage: "dotfiles directory (default: $DOTFILES, else the config's \"dotfiles\", else ~/dotfiles)",
			},
			&cli.StringFlag{
				Name:  "host",
				Usage: "act as this host (default: this machine's hostname)",
			},
		},
		Commands: []*cli.Command{
			setupCommand(),
			dotCommand(),
			themeCommand(),
			versionCommand(),
		},
	}
}

// groupAction is the action of commands that only group others: it shows help, or rejects an
// unknown subcommand.
func groupAction(ctx context.Context, c *cli.Command) error {
	if err := rejectArgs(c); err != nil {
		return err
	}
	return cli.ShowSubcommandHelp(c)
}

// rejectArgs returns an error if c, which takes none, was given arguments: a mistyped subcommand.
func rejectArgs(c *cli.Command) error {
	if c.NArg() == 0 {
		return nil
	}
	return fmt.Errorf("unknown command %q; see `%s --help`", strings.Join(append([]string{c.FullName()}, c.Args().First()), " "), c.FullName())
}

// loadConfig loads polka's config: --config, else ~/.config/polka.json.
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
		return nil, fmt.Errorf("no polka config at %s (see polka's README)", path)
	}
	return config, err
}

// hostname returns --host, else this machine's hostname.
func hostname(c *cli.Command) (string, error) {
	if host := c.String("host"); host != "" {
		return host, nil
	}
	return hostdir.Current()
}

// isTerminal reports whether someone can answer questions asked on f.
func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice == 0 {
		return false
	}
	// /dev/null is a character device too.
	null, err := os.Stat(os.DevNull)
	return err != nil || !os.SameFile(info, null)
}

// dotfilesDir returns the dotfiles directory: flag if set, else $DOTFILES, else configured (from
// polka's config), else ~/dotfiles, else the current directory if it's named "dotfiles".
func dotfilesDir(flag, configured string) (string, error) {
	if flag != "" {
		if info, err := os.Stat(flag); err != nil || !info.IsDir() {
			return "", fmt.Errorf("--dotfiles %s: not a directory", flag)
		}
		return flag, nil
	}
	candidates := []string{os.Getenv("DOTFILES"), configured}
	if home, err := os.UserHomeDir(); err == nil {
		candidates = append(candidates, filepath.Join(home, "dotfiles"))
	}
	if cwd, err := os.Getwd(); err == nil && filepath.Base(cwd) == "dotfiles" {
		candidates = append(candidates, cwd)
	}
	for _, dir := range candidates {
		if dir == "" {
			continue
		}
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			return dir, nil
		}
	}
	return "", errors.New("can't find dotfiles directory: set $DOTFILES, \"dotfiles\" in polka's config, or use --dotfiles")
}
