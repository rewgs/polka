package main

import (
	"context"
	// "errors"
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
								Usage:   "create a subdirectory in the dots directory for the current host.",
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
			// dotfilesDir := getDotfilesDir()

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

func getDotfilesDir() string {
	dotfilesDir, exists := os.LookupEnv("DOTFILES")
	if !exists {
		dir, err := os.Getwd()
		if err != nil {
			log.Fatal(err)
		}

		if filepath.Base(dir) == "dotfiles" {
			return dir
		}
	}
	return dotfilesDir
}
