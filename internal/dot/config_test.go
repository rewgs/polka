package dot

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The fixtures in testdata/ are copies of real dot.json files from the dotfiles repo.

func TestLoadConfigFixtures(t *testing.T) {
	tests := []struct {
		dir      string
		name     string
		exe      string
		hosts    string
		strategy Strategy
		hostPath string
		reload   bool
	}{
		{"kitty", "kitty", "", "dots", StrategyLink, "dots/{host}/themes/overrides/{theme}.conf", true},
		{"nvim", "neovim", "nvim", "dots/lua/machines", StrategyLink, "dots/lua/machines/{host}/themes/overrides/{theme}.lua", true},
		{"btop", "btop", "", "dots", StrategyConcat, "dots/{host}/themes/overrides/{theme}.theme", true},
		{"weechat", "weechat", "", "", StrategyConcat, "dots/themes/overrides/{host}/{theme}.theme", true},
	}
	for _, tt := range tests {
		t.Run(tt.dir, func(t *testing.T) {
			c, err := LoadConfig(filepath.Join("testdata", tt.dir, "dot.json"))
			if err != nil {
				t.Fatal(err)
			}
			if c.Name != tt.name || c.Exe != tt.exe || c.Hosts != tt.hosts {
				t.Errorf("name/exe/hosts = %q/%q/%q, want %q/%q/%q", c.Name, c.Exe, c.Hosts, tt.name, tt.exe, tt.hosts)
			}
			if c.Theme == nil {
				t.Fatal("theme: nil")
			}
			if c.Theme.Strategy != tt.strategy {
				t.Errorf("strategy = %q, want %q", c.Theme.Strategy, tt.strategy)
			}
			if c.Theme.Layers.Host != tt.hostPath {
				t.Errorf("layers.host = %q, want %q", c.Theme.Layers.Host, tt.hostPath)
			}
			if (c.Theme.Reload != "") != tt.reload {
				t.Errorf("reload = %q", c.Theme.Reload)
			}
			if got := len(c.Theme.Layers.All()); got != 3 {
				t.Errorf("len(layers) = %d, want 3", got)
			}
		})
	}
}

func TestScriptFor(t *testing.T) {
	kitty, err := LoadConfig(filepath.Join("testdata", "kitty", "dot.json"))
	if err != nil {
		t.Fatal(err)
	}
	nvim, err := LoadConfig(filepath.Join("testdata", "nvim", "dot.json"))
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name   string
		script Script
		goos   string
		want   string
		ok     bool
	}{
		{"string applies to every OS", kitty.Scripts.Setup, "windows", "setup.sh", true},
		{"per-OS", nvim.Scripts.Setup, "windows", "setup.ps1", true},
		{"per-OS", nvim.Scripts.Setup, "linux", "setup.sh", true},
		{"per-OS, missing OS", nvim.Scripts.Setup, "freebsd", "", false},
		{"unset", Script{}, "linux", "", false},
	}
	for _, tt := range tests {
		got, ok := tt.script.For(tt.goos)
		if got != tt.want || ok != tt.ok {
			t.Errorf("%s: For(%q) = %q, %v; want %q, %v", tt.name, tt.goos, got, ok, tt.want, tt.ok)
		}
	}
}

func writeConfig(t *testing.T, dir, contents string) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), dir)
	if err := os.Mkdir(root, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "dot.json")
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadConfigNameDefaultsToDir(t *testing.T) {
	path := writeConfig(t, "alacritty", `{"scripts": {"setup": "setup.sh"}}`)
	c, err := LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if c.Name != "alacritty" {
		t.Errorf("name = %q, want alacritty", c.Name)
	}
	if c.Theme != nil {
		t.Errorf("theme = %+v, want nil", c.Theme)
	}
}

func TestLoadConfigInvalid(t *testing.T) {
	tests := []struct {
		name     string
		contents string
		want     []string // substrings that must all appear in the error
	}{
		{
			"bad script type",
			`{"scripts": {"setup": 3}}`,
			[]string{"script must be a string or an object"},
		},
		{
			"absolute hosts",
			`{"hosts": "/etc/x"}`,
			[]string{"hosts: must be relative"},
		},
		{
			"every theme problem reported at once",
			`{"theme": {
				"themes": [],
				"strategy": "symlink",
				"layers": {"common": "/abs/{theme}.conf", "host": "dots/{host}/x.conf"}
			}}`,
			[]string{
				"theme.themes: must list at least one theme",
				`theme.strategy: must be "link", "concat", or "copy", not "symlink"`,
				"theme.layers.base: required",
				"theme.target: required",
				"theme.layers.common: must be relative",
				"theme.layers.host: must contain {theme}",
			},
		},
		{
			"theme name with a slash",
			`{"theme": {"themes": ["a/b"], "strategy": "link", "layers": {"base": "{theme}"}, "target": "t"}}`,
			[]string{`invalid theme name "a/b"`},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := LoadConfig(writeConfig(t, "app", tt.contents))
			if err == nil {
				t.Fatal("no error")
			}
			for _, want := range tt.want {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error missing %q:\n%v", want, err)
				}
			}
		})
	}
}

func TestDotConfig(t *testing.T) {
	d, err := NewDot("kitty", filepath.Join("testdata", "kitty"))
	if err != nil {
		t.Fatal(err)
	}
	c, err := d.Config()
	if err != nil {
		t.Fatal(err)
	}
	if c.Name != "kitty" {
		t.Errorf("name = %q", c.Name)
	}
}
