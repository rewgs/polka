package main

import (
	"context"
	"log"
	"os"

	"github.com/urfave/cli/v3"
)

func main() {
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
								Name:    "template",
								Aliases: []string{"t"},
								Usage:   "specify the template from which the scaffold should be based",
							},
							&cli.StringFlag{
								Name:    "host-dirs",
								Aliases: []string{"h"},
								Usage:   "create a subdirectory in the dots directory for the current host.",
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
						Name:    "preset",
						Aliases: []string{"p"},
						Usage:   "specify a setup preset",
					},
				},
			},
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		log.Fatal(err)
	}
}
