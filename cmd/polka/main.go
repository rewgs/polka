package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"

	// "github.com/rewgs/polka/internal/polka"
	"github.com/urfave/cli/v3"
)

func main() {
	var presetName string

	cmd := &cli.Command{
		Name:  "polka",
		Usage: "setup one or more of your dotfiles",
		Commands: []*cli.Command{
			{
				Name:  "dot",
				Usage: "specify only one dot to act upon",
				Commands: []*cli.Command{
					{
						Name:  "new",
						Usage: "create a new scaffold for an application's dotfiles",
						Flags: []cli.Flag{
							&cli.StringFlag{
								Name:     "name",
								Aliases:  []string{"n"},
								Required: true,
								Usage:    "the name of the application",
							},
							&cli.StringFlag{
								Name:    "path",
								Aliases: []string{"p"},
								Usage:   "the path in which to place the new dotfiles scaffold",
							},
							&cli.StringFlag{
								Name:    "from-template",
								Aliases: []string{"t"},
								Usage:   "specify the template from which the scaffold should be based",
							},
							&cli.StringFlag{
								Name:    "dir-per-host",
								Aliases: []string{"h"},
								Usage:   "create a subdirectory in the config directory for the current host.",
							},
							&cli.StringSliceFlag{
								Name:    "with-theme(s)",
								Aliases: []string{"T"},
								Usage:   "specify which theme or themes you use with this tool.",
							},
						},
					},
				},
			},
			themeCommand(),
			versionCommand(),
			{
				Name:  "setup",
				Usage: "setup your dotfiles",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:        "preset",
						Aliases:     []string{"p"},
						Usage:       "specify a setup preset",
						Destination: &presetName,
					},
				},
			},
		},
		Action: func(ctx context.Context, c *cli.Command) error {
			// dotfilesDir, err := dotfilesDir("")

			// config, err := polka.NewConfig(path)
			// if err != nil {
			// }

			// preset, err := polka.NewPreset(config, presetName)
			// if err != nil {
			// 	return err
			// }

			// err = preset.Run()
			// if err != nil {
			// 	return err
			// }

			return nil
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		log.Fatal(err)
	}
}

// func getConfigData() (*polka.ConfigData, error) {
// }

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
