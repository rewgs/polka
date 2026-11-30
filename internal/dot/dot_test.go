package dot

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDotInit(t *testing.T) {
	d, err := NewDot("test-dot", t.TempDir())
	if err != nil {
		t.Fatal()
	}

	err = d.Init()
	if err != nil {
		t.Fatal()
	}

	if info, err := os.Stat(filepath.Join(d.Root, "config")); err != nil || !info.IsDir() {
		t.Errorf("Init didn't create the config directory: %v", err)
	}
}
