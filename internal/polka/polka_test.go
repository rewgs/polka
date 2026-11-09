package polka

import (
	"path/filepath"
	"testing"
)

func TestNewConfig(t *testing.T) {
	file := filepath.Join("testdata", "polka.json")
	_, err := NewConfig(file)
	if err != nil {
		t.Fatal(err)
	}
}

func TestPrintPresets(t *testing.T) {
	file := filepath.Join("testdata", "polka.json")
	config, err := NewConfig(file)
	if err != nil {
		t.Fatal(err)
	}

	config.PrintPresets()
}
