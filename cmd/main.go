package main

import (
	"log"
	"os"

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
}
