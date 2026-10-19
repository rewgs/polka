package main

import (
	"log"
	"os"

	"github.com/urfave/cli/v3"

	"github.com/rewgs/polka/internal/dot"
)

func main() {
	pwd, err := os.Getwd()
	if err != nil {
		log.Fatalf("Failed to get pwd: %v", err)
	}

	d, err := dot.NewDot(pwd)
	if err != nil {
		log.Fatal(err)
	}

	for _, s := range d.SetupFiles {
		// run setup file
	}

	// NOTE: This was copied from the old polka app verbatim. Likely bad!
	cmd := &cli.Command{
		Name:  "polka",
		Usage: "create and manage your dotfiles",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "dot",
				Aliases: []string{"d"},
				Usage:   "specify the dot to setup",
			},
			&cli.StringFlag{
				Name:    "dots",
				Aliases: []string{"D"},
				Usage:   "specify multiple dots to setup",
			},
			&cli.StringFlag{
				Name:    "preset",
				Aliases: []string{"p"},
				Usage:   "use the specified dot-setup preset",
			},
		},
		// FIXME: This will enable showing help if no args supplied.
		//
		// Before: func(ctx context.Context, cmd *cli.Command) error {
		// 	// Check if only the app name is provided (no flags or subcommands)
		// 	// os.Args will contain at least the executable path.
		// 	if len(os.Args) <= 1 {
		// 		// No arguments provided, show help.
		// 		// cli.ShowCommandHelp works for the root command (app) too.
		// 		return cli.ShowCommandHelp(ctx, cmd)
		// 	}
		// 	return nil
		// },
		EnableShellCompletion: true,
		Action: func(context.Context, *cli.Command) error {
			fmt.Println("Place-holder")
			return nil
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		log.Fatal(err)
	}
}
