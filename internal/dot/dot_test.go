package dot

import (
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
}
