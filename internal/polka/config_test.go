package polka

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writePolkaJSON(t *testing.T, contents string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "polka.json")
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestFallbacks(t *testing.T) {
	c, err := NewConfig(writePolkaJSON(t, `{"themes": {
		"gruvbox-material": {"fallback": "gruvbox"},
		"gruvbox-material-soft": {"fallback": "gruvbox-material"},
		"onedark": {}
	}}`))
	if err != nil {
		t.Fatal(err)
	}
	fallbacks, err := c.Fallbacks()
	if err != nil {
		t.Fatal(err)
	}
	if len(fallbacks) != 2 || fallbacks["gruvbox-material"] != "gruvbox" || fallbacks["gruvbox-material-soft"] != "gruvbox-material" {
		t.Errorf("fallbacks = %v", fallbacks)
	}
}

func TestFallbacksInvalid(t *testing.T) {
	tests := []struct{ name, contents, want string }{
		{"self", `{"themes": {"a": {"fallback": "a"}}}`, "themes.a.fallback: falls back to itself"},
		{"loop", `{"themes": {"a": {"fallback": "b"}, "b": {"fallback": "a"}}}`, "loop: a -> b -> a"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewConfig(writePolkaJSON(t, tt.contents))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("err = %v, want it to contain %q", err, tt.want)
			}
		})
	}
}
