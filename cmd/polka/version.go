package main

import (
	"context"
	"fmt"
	"runtime/debug"
	"strings"

	"github.com/urfave/cli/v3"
)

// buildVersion is what polka knows about the commit it was built from.
type buildVersion struct {
	// Commit is the git commit, or "" if unknown. Built from a git checkout (make build/install),
	// it's the full hash; via `go install ...@<ref>`, it's the 12-character prefix in the module's
	// pseudo-version.
	Commit string
	// Modified is true if the checkout had uncommitted changes.
	Modified bool
	// Version is the module version: a tag or pseudo-version via `go install`, "(devel)" when
	// built from a checkout.
	Version string
}

func readBuildVersion() buildVersion {
	var v buildVersion
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return v
	}
	v.Version = info.Main.Version
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			v.Commit = s.Value
		case "vcs.modified":
			v.Modified = s.Value == "true"
		}
	}
	if v.Commit == "" {
		v.Commit = pseudoVersionCommit(v.Version)
	}
	return v
}

// pseudoVersionCommit returns the commit at the end of a Go pseudo-version
// (v0.0.0-20261128201044-4752c22e1f3a), or "" if version isn't one.
func pseudoVersionCommit(version string) string {
	version, _, _ = strings.Cut(version, "+") // e.g. +incompatible, +dirty
	i := strings.LastIndex(version, "-")
	if i < 0 || len(version)-i-1 != 12 {
		return ""
	}
	commit := version[i+1:]
	if strings.Trim(commit, "0123456789abcdef") != "" {
		return ""
	}
	return commit
}

func versionCommand() *cli.Command {
	return &cli.Command{
		Name:  "version",
		Usage: "print the git commit polka was built from",
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:  "commit",
				Usage: "print only the commit hash (nothing if unknown), for scripts",
			},
		},
		Action: func(ctx context.Context, c *cli.Command) error {
			v := readBuildVersion()
			out := c.Root().Writer
			if c.Bool("commit") {
				if v.Commit != "" {
					fmt.Fprintln(out, v.Commit)
				}
				return nil
			}
			switch {
			case v.Commit == "":
				fmt.Fprintf(out, "polka %s (commit unknown)\n", v.Version)
			case v.Modified:
				fmt.Fprintf(out, "polka %s (with uncommitted changes)\n", v.Commit)
			default:
				fmt.Fprintf(out, "polka %s\n", v.Commit)
			}
			return nil
		},
	}
}
