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
		{"kitty", "kitty", "", "config", StrategyLink, "config/{host}/themes/overrides/{theme}.conf", true},
		{"nvim", "neovim", "nvim", "config/lua/machines", StrategyLink, "config/lua/machines/{host}/themes/overrides/{theme}.lua", true},
		{"btop", "btop", "", "config", StrategyConcat, "config/{host}/themes/overrides/{theme}.theme", true},
		{"weechat", "weechat", "", "", StrategyConcat, "config/themes/overrides/{host}/{theme}.theme", true},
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
		{"string applies to every OS", kitty.Setup.Script, "windows", "scripts/setup.sh", true},
		{"per-OS", nvim.Setup.Script, "windows", "scripts/setup.ps1", true},
		{"per-OS", nvim.Setup.Script, "linux", "scripts/setup.sh", true},
		{"per-OS, missing OS", nvim.Setup.Script, "freebsd", "", false},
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
	path := writeConfig(t, "alacritty", `{"setup": "setup.sh"}`)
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
			`{"setup": {"script": 3}}`,
			[]string{"script must be a string or an object"},
		},
		{
			"absolute hosts",
			`{"hosts": "/etc/x"}`,
			[]string{`hosts: "/etc/x" must be "config" or`},
		},
		{
			"every theme problem reported at once",
			`{"theme": {
				"strategy": "symlink",
				"layers": {"common": "/abs/{theme}.conf", "host": "config/{host}/x.conf"}
			}}`,
			[]string{
				`theme.strategy: must be "link", "concat", "copy", or "repoint", not "symlink"`,
				"theme.layers.base: required",
				"theme.target: required",
				"theme.layers.common: must be relative",
				"theme.layers.host: must contain {theme}",
			},
		},
		{"hosts outside config", `{"hosts": "machines"}`, []string{"hosts:"}},
		{"hosts escapes config", `{"hosts": "config/../machines"}`, []string{"hosts:"}},
		{"hosts merely starts with config", `{"hosts": "configs"}`, []string{"hosts:"}},
		{"setup of the wrong type", `{"setup": 3}`, []string{"setup must be a script or an object"}},
		{"empty setup", `{"setup": {}}`, []string{"setup: needs a config"}},
		{"empty setup script", `{"setup": ""}`, []string{"setup: needs a config"}},
		{"the old keys", `{"scripts": {"setup": "x"}}`, []string{`unknown field "scripts"`}},
		{"unknown key", `{"setup": {"dependancies": []}}`, []string{`unknown field "dependancies"`}},
		{"unknown key in an entry", `{"setup": {"config": [{"dest": "~/x"}]}}`, []string{`unknown field "dest"`}},
		{"unknown key in an OS's entry", `{"setup": {"config": {"linux": [{"dst": "~/x", "hots": true}]}}}`, []string{`unknown field "hots"`}},
		{"unknown key in theme", `{"theme": {"theme": {"a": "b"}}}`, []string{`unknown field "theme"`}},
		{"theme script without themes", `{"theme": {"script": "x.sh"}}`, []string{"theme.themes: required without a strategy"}},
		{"theme script with layers", `{"theme": {"themes": {"a": "A"}, "target": "x"}}`, []string{"theme.layers, theme.target: only with a strategy"}},
		{"theme script outside the dot", `{"theme": {"themes": {"a": "A"}, "script": "~/x.sh"}}`, []string{"theme.script: must be relative"}},
		{"strategy with themes", `{"theme": {"strategy": "link", "layers": {"base": "{theme}"}, "target": "x", "themes": {"a": "A"}}}`, []string{"theme.script, theme.themes: only without a strategy"}},
		{"trailing data", `{"name": "a"} {}`, []string{"after the end"}},
		{"config of the wrong type", `{"setup": {"config": 3}}`, []string{"must be a destination or a list"}},
		{"unknown OS", `{"setup": {"config": {"macOS": "~/x"}, "script": {"osx": "a.sh"}}}`, []string{`setup.config: unknown OS "macOS"`, `setup.script: unknown OS "osx"`}},
		{"null OS", `{"setup": {"config": {"linux": null}}}`, []string{"setup.config.linux: must be"}},
		{
			"every setup problem reported at once",
			`{"setup": {"config": [
				{"dst": "relative"}, {}, {"dst": "~"}, {"dst": "~/a", "src": "../x"}, {"dst": "~/b", "src": "/abs"}, {"dst": "~/c", "host": true}
			], "dependencies": [{"git": "--upload-pack=x", "dst": "~/d"}, {"git": "u"}]}}`,
			[]string{
				"setup.config[0].dst: \"relative\" must be absolute", "setup.config[1].dst: required", "setup.config[2].dst: can't replace the home",
				"setup.config[3].src:", "setup.config[4].src:", "setup.config[5].host: needs", "setup.dependencies[0].git: invalid", "setup.dependencies[1].dst: required",
			},
		},
		{"string form: home", `{"setup": {"config": "~"}}`, []string{"can't replace the home"}},
		{"string form: empty", `{"setup": {"config": ""}}`, []string{"dst: required"}},
		{
			"base layer depends on the host",
			`{"theme": {"strategy": "link", "layers": {"base": "config/{host}/{theme}.conf"}, "target": "t"}}`,
			[]string{"theme.layers.base: mustn't contain {host}"},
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
