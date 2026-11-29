package polka

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func writeConfig(t *testing.T, contents string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestConfig(t *testing.T) {
	c, err := NewConfig(writeConfig(t, `{
		"dotfiles": "~/dotfiles",
		"themes": [
			{"name": "onedark"},
			{"name": "gruvbox-material", "fallback": "gruvbox"},
			{"name": "gruvbox-material-soft", "fallback": "gruvbox-material"}
		]
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if got := c.Themes(); !slices.Equal(got, []string{"onedark", "gruvbox-material", "gruvbox-material-soft"}) {
		t.Errorf("Themes = %v, want config order", got)
	}
	fallbacks := c.Fallbacks()
	if len(fallbacks) != 2 || fallbacks["gruvbox-material"] != "gruvbox" || fallbacks["gruvbox-material-soft"] != "gruvbox-material" {
		t.Errorf("Fallbacks = %v", fallbacks)
	}
	home, _ := os.UserHomeDir()
	if got := c.Dotfiles(); got != filepath.Join(home, "dotfiles") {
		t.Errorf("Dotfiles = %q", got)
	}
}

func TestConfigInvalid(t *testing.T) {
	tests := []struct{ name, contents, want string }{
		{"self", `{"themes": [{"name": "a", "fallback": "a"}]}`, `"a" falls back to itself`},
		{"loop", `{"themes": [{"name": "a", "fallback": "b"}, {"name": "b", "fallback": "a"}]}`, "fallback loop: a -> b -> a"},
		{"duplicate", `{"themes": [{"name": "a"}, {"name": "a"}]}`, `"a" is listed twice`},
		{"no name", `{"themes": [{"fallback": "a"}]}`, `themes[0]: invalid name ""`},
		{"slash", `{"themes": [{"name": "a/b"}]}`, `invalid name "a/b"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewConfig(writeConfig(t, tt.contents))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("err = %v, want it to contain %q", err, tt.want)
			}
		})
	}
}

func TestDefaultConfigPath(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "/cfg")
	if got, _ := DefaultConfigPath(); got != "/cfg/polka/config.json" {
		t.Errorf("got %q", got)
	}
	t.Setenv("XDG_CONFIG_HOME", "")
	home, _ := os.UserHomeDir()
	if got, _ := DefaultConfigPath(); got != filepath.Join(home, ".config", "polka", "config.json") {
		t.Errorf("got %q", got)
	}
}
