package theme

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rewgs/polka/internal/dot"
	"github.com/rewgs/polka/internal/state"
)

// fixture is a temporary dotfiles dir, home dir, and state dir.
type fixture struct {
	t        *testing.T
	dotfiles string
	home     string
	stateDir string
}

func newFixture(t *testing.T) *fixture {
	root := t.TempDir()
	f := &fixture{
		t:        t,
		dotfiles: filepath.Join(root, "dotfiles"),
		home:     filepath.Join(root, "home"),
		stateDir: filepath.Join(root, "home", ".local", "state", "polka"),
	}
	for _, dir := range []string{f.dotfiles, f.home} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return f
}

// write creates a file under the dotfiles dir.
func (f *fixture) write(rel, contents string) {
	f.t.Helper()
	path := filepath.Join(f.dotfiles, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		f.t.Fatal(err)
	}
}

// addTerm adds a link-strategy dot "term" with per-host dirs, like kitty:
// onedark (base + common + rewgs-a host override) and gruvbox (base only).
func (f *fixture) addTerm(reload string) {
	f.write("term/dot.json", `{
		"name": "term",
		"hosts": "config",
		"theme": {
			"strategy": "link",
			"layers": {
				"base": "config/common/themes/{theme}.conf",
				"common": "config/common/themes/overrides/{theme}.conf",
				"host": "config/{host}/themes/overrides/{theme}.conf"
			},
			"target": "~/.local/state/polka/theme/term",
			"reload": `+jsonString(reload)+`
		}
	}`)
	f.write("term/config/common/themes/onedark.conf", "bg onedark\n")
	f.write("term/config/common/themes/gruvbox.conf", "bg gruvbox\n")
	f.write("term/config/common/themes/overrides/onedark.conf", "fg common\n")
	f.write("term/config/rewgs-a/themes/overrides/onedark.conf", "fg host-a\n")
	f.write("term/config/rewgs-a/term.conf", "")
	f.write("term/config/rewgs-b/term.conf", "")
}

// addMonitor adds a concat-strategy dot "monitor" without per-host dirs, like btop/weechat.
func (f *fixture) addMonitor() {
	f.write("monitor/dot.json", `{
		"theme": {
			"strategy": "concat",
			"layers": {
				"base": "themes/{theme}.theme",
				"host": "themes/overrides/{host}/{theme}.theme"
			},
			"target": "themes/current.theme"
		}
	}`)
	f.write("monitor/themes/onedark.theme", "bg=1\nfg=2") // no trailing newline
	f.write("monitor/themes/overrides/rewgs-a/onedark.theme", "fg=3\n")
}

func jsonString(s string) string {
	return `"` + strings.ReplaceAll(s, `"`, `\"`) + `"`
}

func (f *fixture) switcher(host string) (*Switcher, *bytes.Buffer) {
	out := &bytes.Buffer{}
	return &Switcher{
		DotfilesDir: f.dotfiles,
		StateDir:    f.stateDir,
		Hostname:    host,
		Home:        f.home,
		Out:         out,
		LookPath:    func(string) (string, error) { return "/bin/true", nil },
	}, out
}

func (f *fixture) readlink(rel string) string {
	f.t.Helper()
	target, err := os.Readlink(filepath.Join(f.stateDir, "theme", rel))
	if err != nil {
		f.t.Fatal(err)
	}
	return target
}

func (f *fixture) read(path string) string {
	f.t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		f.t.Fatal(err)
	}
	return string(data)
}

func TestApplyLink(t *testing.T) {
	f := newFixture(t)
	f.addTerm("")
	s, out := f.switcher("rewgs-a")

	if err := s.Apply("onedark"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	themes := filepath.Join(f.dotfiles, "term", "config")
	want := map[string]string{
		"term/base.conf":   filepath.Join(themes, "common/themes/onedark.conf"),
		"term/common.conf": filepath.Join(themes, "common/themes/overrides/onedark.conf"),
		"term/host.conf":   filepath.Join(themes, "rewgs-a/themes/overrides/onedark.conf"),
	}
	for link, target := range want {
		if got := f.readlink(link); got != target {
			t.Errorf("%s -> %s, want %s", link, got, target)
		}
	}
	if cur, _ := state.CurrentTheme(f.stateDir); cur != "onedark" {
		t.Errorf("current = %q", cur)
	}

	// Switching relinks in place; layers with no file point at the empty file.
	if err := s.Apply("gruvbox"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	empty := filepath.Join(f.stateDir, "theme", "empty")
	if got := f.readlink("term/common.conf"); got != empty {
		t.Errorf("common.conf -> %s, want empty file", got)
	}
	if got := f.readlink("term/host.conf"); got != empty {
		t.Errorf("host.conf -> %s, want empty file", got)
	}
	if got := f.read(filepath.Join(f.stateDir, "theme", "term", "base.conf")); got != "bg gruvbox\n" {
		t.Errorf("base.conf reads %q", got)
	}
}

func TestApplyConcat(t *testing.T) {
	f := newFixture(t)
	f.addMonitor()
	s, out := f.switcher("rewgs-a")

	if err := s.Apply("onedark"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	got := f.read(filepath.Join(f.dotfiles, "monitor", "themes", "current.theme"))
	if want := "bg=1\nfg=2\n\nfg=3\n"; got != want {
		t.Errorf("current.theme = %q, want %q", got, want)
	}
}

func TestApplyConcatReplacesSymlinkWithoutWritingThrough(t *testing.T) {
	f := newFixture(t)
	f.addMonitor()
	f.write("monitor/themes/precious.theme", "keep me\n")
	target := filepath.Join(f.dotfiles, "monitor", "themes", "current.theme")
	if err := os.Symlink("precious.theme", target); err != nil {
		t.Fatal(err)
	}

	s, out := f.switcher("rewgs-a")
	if err := s.Apply("onedark"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if got := f.read(filepath.Join(f.dotfiles, "monitor", "themes", "precious.theme")); got != "keep me\n" {
		t.Errorf("wrote through the symlink: precious.theme = %q", got)
	}
	if info, _ := os.Lstat(target); info.Mode()&os.ModeSymlink != 0 {
		t.Error("current.theme is still a symlink")
	}
}

func TestApplyCopy(t *testing.T) {
	f := newFixture(t)
	f.write("chat/dot.json", `{"theme": { "strategy": "copy",
		"layers": {"base": "{theme}.toml", "common": "overrides/{theme}.toml", "host": "overrides/{host}/{theme}.toml"},
		"target": "current.toml"
	}}`)
	f.write("chat/onedark.toml", "base\n")
	f.write("chat/overrides/onedark.toml", "common\n")
	s, out := f.switcher("rewgs-a")

	if err := s.Apply("onedark"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if got := f.read(filepath.Join(f.dotfiles, "chat", "current.toml")); got != "common\n" {
		t.Errorf("current.toml = %q, want the last existing layer", got)
	}
}

// addMux adds a repoint-strategy dot "mux", like tmux: the config sources ~/.config/mux/theme.conf,
// which setup links to the host's default theme file.
func (f *fixture) addMux() string {
	f.write("mux/dot.json", `{"theme": { "strategy": "repoint",
		"layers": {"base": "config/common/themes/{theme}.conf", "host": "config/{host}/themes/{theme}.conf"},
		"target": "~/.config/mux/theme.conf"
	}}`)
	f.write("mux/config/rewgs-a/theme.conf", "plugin onedark\n")
	f.write("mux/config/common/themes/onedark.conf", "plugin onedark\n")
	f.write("mux/config/common/themes/gruvbox.conf", "plugin gruvbox\n")
	f.write("mux/config/rewgs-a/themes/gruvbox.conf", "plugin gruvbox light\n")
	link := filepath.Join(f.home, ".config", "mux", "theme.conf")
	if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
		f.t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(f.dotfiles, "mux/config/rewgs-a/theme.conf"), link); err != nil {
		f.t.Fatal(err)
	}
	return link
}

func TestApplyRepoint(t *testing.T) {
	f := newFixture(t)
	link := f.addMux()
	s, out := f.switcher("rewgs-a")

	for theme, want := range map[string]string{
		"onedark": "mux/config/common/themes/onedark.conf",
		"gruvbox": "mux/config/rewgs-a/themes/gruvbox.conf", // the last layer that exists
	} {
		if err := s.Apply(theme); err != nil {
			t.Fatalf("%s: %v\n%s", theme, err, out)
		}
		got, err := os.Readlink(link)
		if err != nil {
			t.Fatal(err)
		}
		if want := filepath.Join(f.dotfiles, want); got != want {
			t.Errorf("%s: theme.conf -> %s, want %s", theme, got, want)
		}
	}
	if got := f.read(filepath.Join(f.dotfiles, "mux/config/rewgs-a/theme.conf")); got != "plugin onedark\n" {
		t.Errorf("wrote through the symlink: the default theme.conf = %q", got)
	}
}

func TestApplyRepointLeavesRealFileAlone(t *testing.T) {
	f := newFixture(t)
	link := f.addMux()
	if err := os.Remove(link); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(link, []byte("mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	s, out := f.switcher("rewgs-a")
	if err := s.Apply("gruvbox"); err == nil {
		t.Errorf("replacing a real file didn't fail\n%s", out)
	}
	if got := f.read(link); got != "mine\n" {
		t.Errorf("theme.conf = %q, want it untouched", got)
	}
}

// addEditor adds a script dot "editor", like VS Code: its script records its environment in
// <dotfiles>/editor/ran.
func (f *fixture) addEditor(script string) {
	f.write("editor/dot.json", `{"hosts": "config", "theme": {"themes": {"onedark": "One Dark Pro", "gruvbox": "Gruvbox Dark Hard"}}}`)
	f.write("editor/config/rewgs-a/settings.json", "{}")
	if script == "" {
		script = `#!/bin/sh
echo "$POLKA_THEME|$POLKA_THEME_VALUE|$POLKA_HOST|$POLKA_STATE_DIR|$POLKA_NO_RELOAD|$(pwd)" > ran
`
	}
	f.write("editor/scripts/theme.sh", script)
	if err := os.Chmod(filepath.Join(f.dotfiles, "editor/scripts/theme.sh"), 0o755); err != nil {
		f.t.Fatal(err)
	}
}

func TestApplyScript(t *testing.T) {
	f := newFixture(t)
	f.addEditor("")
	s, out := f.switcher("rewgs-a")
	s.NoReload = true

	if err := s.Apply("onedark"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	root := filepath.Join(f.dotfiles, "editor")
	want := "onedark|One Dark Pro|rewgs-a|" + f.stateDir + "|1|" + root + "\n"
	if got := f.read(filepath.Join(root, "ran")); got != want {
		t.Errorf("script saw %q, want %q", got, want)
	}
}

func TestApplyScriptDryRunDoesntRunIt(t *testing.T) {
	f := newFixture(t)
	f.addEditor("")
	s, out := f.switcher("rewgs-a")
	s.DryRun = true

	if err := s.Apply("gruvbox"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(f.dotfiles, "editor", "ran")); err == nil {
		t.Error("a dry run ran the script")
	}
	if want := `run scripts/theme.sh (theme gruvbox: "Gruvbox Dark Hard")`; !strings.Contains(out.String(), want) {
		t.Errorf("dry run output %q doesn't contain %q", out, want)
	}
}

func TestApplyScriptFailure(t *testing.T) {
	f := newFixture(t)
	f.addEditor("#!/bin/sh\necho 'no such theme' >&2\nexit 3\n")
	s, out := f.switcher("rewgs-a")

	err := s.Apply("onedark")
	if err == nil || !strings.Contains(err.Error(), "no such theme") {
		t.Errorf("err = %v, want the script's message\n%s", err, out)
	}
	if current, _ := state.CurrentTheme(f.stateDir); current != "" {
		t.Errorf("a failed switch recorded the theme %q", current)
	}
}

func TestApplyScriptFallback(t *testing.T) {
	f := newFixture(t)
	f.addEditor("")
	s, out := f.switcher("rewgs-a")
	s.Fallbacks = map[string]string{"gruvbox-material": "gruvbox"}

	if err := s.Apply("gruvbox-material"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if got := f.read(filepath.Join(f.dotfiles, "editor", "ran")); !strings.HasPrefix(got, "gruvbox|Gruvbox Dark Hard|") {
		t.Errorf("script saw %q, want the fallback", got)
	}
}

func TestApplyReload(t *testing.T) {
	f := newFixture(t)
	// The reload command runs from the dot's root.
	f.addTerm("pwd > reloaded")
	s, out := f.switcher("rewgs-a")
	if err := s.Apply("onedark"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if got := strings.TrimSpace(f.read(filepath.Join(f.dotfiles, "term", "reloaded"))); got != filepath.Join(f.dotfiles, "term") {
		t.Errorf("reload ran in %q", got)
	}

	// --no-reload skips it.
	os.Remove(filepath.Join(f.dotfiles, "term", "reloaded"))
	s.NoReload = true
	if err := s.Apply("gruvbox"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(f.dotfiles, "term", "reloaded")); err == nil {
		t.Error("reload ran with NoReload")
	}
}

func TestApplyReloadFailureIsAWarning(t *testing.T) {
	f := newFixture(t)
	f.addTerm("echo boom >&2; exit 3")
	s, out := f.switcher("rewgs-a")
	if err := s.Apply("onedark"); err != nil {
		t.Fatalf("reload failure returned an error: %v", err)
	}
	if !strings.Contains(out.String(), "term: applied, but exit status 3: boom") {
		t.Errorf("output:\n%s", out)
	}
	if cur, _ := state.CurrentTheme(f.stateDir); cur != "onedark" {
		t.Errorf("current = %q", cur)
	}
}

func TestApplySkipsUnsupportedAndUninstalled(t *testing.T) {
	f := newFixture(t)
	f.addTerm("")
	f.addMonitor() // has no gruvbox
	s, out := f.switcher("rewgs-a")
	s.LookPath = func(file string) (string, error) {
		if file == "term" {
			return "", errors.New("not found")
		}
		return "/bin/true", nil
	}

	if err := s.Apply("gruvbox"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	for _, want := range []string{"monitor: skipped (no gruvbox theme)", "term: skipped (not installed)"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
	if cur, _ := state.CurrentTheme(f.stateDir); cur != "" {
		t.Errorf("current = %q, want unchanged when nothing applied", cur)
	}
}

// A dot has a theme when its base file exists; without one, the dot is left alone.
func TestApplyWithoutBaseFileSkipsThatDot(t *testing.T) {
	f := newFixture(t)
	f.addTerm("")
	f.addMonitor()
	os.Remove(filepath.Join(f.dotfiles, "monitor", "themes", "onedark.theme"))
	s, out := f.switcher("rewgs-a")

	if err := s.Apply("onedark"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	for _, want := range []string{"monitor: skipped (no onedark theme)", "term: applied"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
	if _, err := os.Stat(filepath.Join(f.dotfiles, "monitor", "themes", "current.theme")); err == nil {
		t.Error("monitor was changed")
	}
}

func TestApplyDryRunChangesNothing(t *testing.T) {
	f := newFixture(t)
	f.addTerm("touch reloaded")
	f.addMonitor()
	s, out := f.switcher("rewgs-a")
	s.DryRun = true

	if err := s.Apply("onedark"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(f.stateDir); err == nil {
		t.Error("dry run created the state dir")
	}
	if _, err := os.Stat(filepath.Join(f.dotfiles, "monitor", "themes", "current.theme")); err == nil {
		t.Error("dry run wrote current.theme")
	}
	for _, want := range []string{"link ", "host.conf -> ", "write ", "run touch reloaded"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("dry run output missing %q:\n%s", want, out)
		}
	}
}

func TestApplyOnly(t *testing.T) {
	f := newFixture(t)
	f.addTerm("")
	f.addMonitor()
	s, out := f.switcher("rewgs-a")
	s.Only = []string{"monitor"}

	if err := s.Apply("onedark"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if strings.Contains(out.String(), "term") {
		t.Errorf("applied to term:\n%s", out)
	}
	if cur, _ := state.CurrentTheme(f.stateDir); cur != "" {
		t.Errorf("current = %q, want unchanged by --only", cur)
	}

	s.Only = []string{"nope"}
	if err := s.Apply("onedark"); err == nil {
		t.Error("no error for unknown --only dot")
	}
}

func TestHostWithoutConfig(t *testing.T) {
	override := "term/config/rewgs-a/themes/overrides/onedark.conf"
	tests := []struct {
		name            string
		saved, fallback string
		want            string // "" for the empty file
	}{
		{"nothing to go on: host layer skipped", "", "", ""},
		{"saved choice", "rewgs-a", "", override},
		{"configured fallback", "", "rewgs-a", override},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t)
			f.addTerm("")
			if tt.saved != "" {
				if err := (state.Hosts{"term": tt.saved}).Save(f.stateDir); err != nil {
					t.Fatal(err)
				}
			}
			s, out := f.switcher("rewgs-new")
			s.HostFallback = tt.fallback
			if err := s.Apply("onedark"); err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			want := filepath.Join(f.stateDir, "theme", "empty")
			if tt.want != "" {
				want = filepath.Join(f.dotfiles, tt.want)
			} else if !strings.Contains(out.String(), `no host config for "rewgs-new"`) {
				t.Errorf("output:\n%s", out)
			}
			if got := f.readlink("term/host.conf"); got != want {
				t.Errorf("host.conf -> %s, want %s", got, want)
			}
			if _, err := os.Stat(filepath.Join(f.dotfiles, "term/config/rewgs-new")); err == nil {
				t.Error("applying a theme created a host config")
			}
		})
	}
}

func TestThemes(t *testing.T) {
	f := newFixture(t)
	f.addTerm("")
	f.addMonitor()
	s, _ := f.switcher("rewgs-a")
	s.Available = []string{"onedark", "gruvbox", "solarized"}
	names, byTheme, err := s.Themes()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(names, ",") != "onedark,gruvbox,solarized" {
		t.Errorf("names = %v, want the configured order", names)
	}
	if supportString(byTheme["onedark"]) != "monitor,term" || supportString(byTheme["gruvbox"]) != "term" {
		t.Errorf("byTheme = %v", byTheme)
	}
	if len(byTheme["solarized"]) != 0 {
		t.Errorf("solarized applies to %v; no dot has it", byTheme["solarized"])
	}
}

func supportString(s []Support) string {
	var parts []string
	for _, sup := range s {
		parts = append(parts, sup.String())
	}
	return strings.Join(parts, ",")
}

// addGruvboxMaterialTool adds a dot "editor" that has gruvbox-material but not gruvbox.
func (f *fixture) addGruvboxMaterialTool() {
	f.write("editor/dot.json", `{"theme": { "strategy": "concat",
		"layers": {"base": "{theme}.lua"}, "target": "current.lua"
	}}`)
	f.write("editor/onedark.lua", "onedark\n")
	f.write("editor/gruvbox-material.lua", "gruvbox-material\n")
}

func TestFallback(t *testing.T) {
	f := newFixture(t)
	f.addTerm("")              // has gruvbox, not gruvbox-material
	f.addMonitor()             // has neither
	f.addGruvboxMaterialTool() // has gruvbox-material
	s, out := f.switcher("rewgs-a")
	s.Available = []string{"onedark", "gruvbox-material"}
	s.Fallbacks = map[string]string{"gruvbox-material": "gruvbox"}

	if err := s.Apply("gruvbox-material"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if got := f.read(filepath.Join(f.stateDir, "theme", "term", "base.conf")); got != "bg gruvbox\n" {
		t.Errorf("term base.conf = %q, want the gruvbox fallback", got)
	}
	if got := f.read(filepath.Join(f.dotfiles, "editor", "current.lua")); got != "gruvbox-material\n" {
		t.Errorf("editor = %q, want its own gruvbox-material", got)
	}
	for _, want := range []string{
		"term (gruvbox, standing in for gruvbox-material): applied",
		"editor: applied",
		"monitor: skipped (no gruvbox-material theme)",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
	if cur, _ := state.CurrentTheme(f.stateDir); cur != "gruvbox-material" {
		t.Errorf("current = %q, want the requested theme, not the fallback", cur)
	}

	names, support, err := s.Themes()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(names, ",") != "onedark,gruvbox-material" {
		t.Errorf("names = %v, want only the configured themes (not the fallback)", names)
	}
	if got := supportString(support["gruvbox-material"]); got != "editor,term via gruvbox" {
		t.Errorf("gruvbox-material support = %q", got)
	}
}

func TestFallbackChain(t *testing.T) {
	f := newFixture(t)
	f.addTerm("")
	s, out := f.switcher("rewgs-a")
	// Only reachable through a two-step chain; no dot has "gruvbox-material-soft" itself.
	s.Available = []string{"gruvbox-material-soft"}
	s.Fallbacks = map[string]string{"gruvbox-material-soft": "gruvbox-material", "gruvbox-material": "gruvbox"}

	names, _, err := s.Themes()
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(names, "gruvbox-material-soft") {
		t.Errorf("names = %v, want the chained theme listed", names)
	}
	if err := s.Apply("gruvbox-material-soft"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if got := f.read(filepath.Join(f.stateDir, "theme", "term", "base.conf")); got != "bg gruvbox\n" {
		t.Errorf("base.conf = %q", got)
	}
}

func TestNewPlanUnsupported(t *testing.T) {
	_, err := NewPlan(dot.Loaded{Root: t.TempDir(), Config: &dot.Config{Name: "x"}}, Context{Theme: "onedark"})
	if !errors.Is(err, ErrUnsupported) {
		t.Errorf("err = %v, want ErrUnsupported", err)
	}
}
