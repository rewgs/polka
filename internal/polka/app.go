package polka

import (
	"errors"
	"log"
	"os"
	"path/filepath"
)

type App struct {
	Root string
}

func NewApp(opts ...option) (*App, error) {
	a := App{}

	for _, o := range opts {
		o(&a)
	}

	if a.Root == "" {
		a.Root = getDotfilesDir()
	}

	return &a, nil
}

// func (a *App) GetConfigData() {
// path, contents := a.getConfigFile()
// TODO: Read contents, parse
// }

func (a *App) getConfigFile() (path string, contents []byte) {
	path = filepath.Join(a.Root, "polka.json")
	contents, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("could not find polka.json file in %s\n", a.Root)
	}
	if errors.Is(err, os.ErrNotExist) {
		log.Fatalf("could not find polka.json file in %s\n", a.Root)
	}
	return
}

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

// func getConfigfile()
// 		dotfilesDir = filepath.Join(cwd, "polka.json")
// 		if dotfilesDir == "" {
// 			log.Fatalf("directory does not contain a polka.json file: %s\n", dotfilesDir)
// 		}

type option func(a *App)

func WithRootDir(path string) option {
	return func(a *App) {
		a.Root = path
	}
}
