package setup

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rewgs/polka/internal/dot"
	"github.com/rewgs/polka/internal/hostdir"
)

type fixture struct {
	t              *testing.T
	home, dotfiles string
	env            Env
}

func newFixture(t *testing.T) *fixture {
	home := t.TempDir()
	f := &fixture{t: t, home: home, dotfiles: filepath.Join(home, "dotfiles")}
	f.env = Env{DotfilesDir: f.dotfiles, Home: home, GOOS: "linux", Hostname: "me", BackupSuffix: ".bak"}
	return f
}

// write creates a file under the home directory.
func (f *fixture) write(rel, contents string) {
	f.t.Helper()
	path := filepath.Join(f.home, rel)
	os.MkdirAll(filepath.Dir(path), 0o755)
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		f.t.Fatal(err)
	}
}

func (f *fixture) symlink(target, rel string) {
	f.t.Helper()
	path := filepath.Join(f.home, rel)
	os.MkdirAll(filepath.Dir(path), 0o755)
	if err := os.Symlink(target, path); err != nil {
		f.t.Fatal(err)
	}
}

// dot writes and loads dotfiles/app/dot.json.
func (f *fixture) dot(json string) dot.Loaded {
	f.t.Helper()
	f.write("dotfiles/app/dot.json", json)
	c, err := dot.LoadConfig(filepath.Join(f.dotfiles, "app/dot.json"))
	if err != nil {
		f.t.Fatal(err)
	}
	return dot.Loaded{Root: filepath.Join(f.dotfiles, "app"), Config: c}
}

func (f *fixture) plan(d dot.Loaded) *Plan {
	f.t.Helper()
	p, err := NewPlan(d, f.env)
	if err != nil {
		f.t.Fatal(err)
	}
	return p
}

// setup plans and executes, then checks that planning again finds nothing to do.
func (f *fixture) setup(d dot.Loaded) *Plan {
	f.t.Helper()
	p := f.plan(d)
	var out bytes.Buffer
	if err := p.Execute(f.env, &out); err != nil {
		f.t.Fatalf("%v\n%s", err, out.String())
	}
	for _, s := range f.plan(d).Pending() {
		if s.Kind != RunScript {
			f.t.Errorf("not idempotent: would %s", s.Describe(f.home))
		}
	}
	return p
}

func (f *fixture) wantLink(rel, target string) {
	f.t.Helper()
	got, err := os.Readlink(filepath.Join(f.home, rel))
	if err != nil || got != filepath.Join(f.home, target) {
		f.t.Errorf("%s -> %q (%v), want %s", rel, got, err, target)
	}
}

func (f *fixture) wantFile(rel, contents string) {
	f.t.Helper()
	data, err := os.ReadFile(filepath.Join(f.home, rel))
	if err != nil || string(data) != contents {
		f.t.Errorf("%s = %q (%v), want %q", rel, data, err, contents)
	}
}

func TestStringForm(t *testing.T) {
	f := newFixture(t)
	f.write("dotfiles/app/config/a.conf", "a")
	f.setup(f.dot(`{"setup": {"config": "~/.config/app"}}`))
	f.wantLink(".config/app", "dotfiles/app/config")
}

func TestStringFormWithHosts(t *testing.T) {
	f := newFixture(t)
	f.write("dotfiles/app/config/me/a.conf", "a")
	f.setup(f.dot(`{"hosts": "config", "setup": {"config": "~/.config/app"}}`))
	f.wantLink(".config/app", "dotfiles/app/config/me")
}

func TestPerOS(t *testing.T) {
	f := newFixture(t)
	f.write("dotfiles/app/config/a.conf", "a")
	d := f.dot(`{"setup": {"config": {"darwin": "~/Library/app", "linux": [{"src": "a.conf", "dst": "~/.a"}]}}}`)
	f.setup(d)
	f.wantLink(".a", "dotfiles/app/config/a.conf")
	f.env.GOOS = "windows"
	if _, err := NewPlan(d, f.env); !errors.Is(err, ErrNothing) {
		t.Errorf("err = %v, want ErrNothing", err)
	}
}

// tmux's shape: contents of the host directory, a second link to one of them, and a real
// directory that other things (plugins) live in.
func TestContents(t *testing.T) {
	f := newFixture(t)
	f.write("dotfiles/app/config/me/app.conf", "a")
	f.write("dotfiles/app/config/me/keys/k.conf", "k")
	f.write("dotfiles/app/config/me/.hidden", "h")
	f.write(".config/app/plugins/p", "mine")
	f.setup(f.dot(`{"hosts": "config", "setup": {"config": [
		{"host": true, "contents": true, "dst": "~/.config/app"},
		{"host": true, "src": "app.conf", "dst": "~/.app.conf"}
	]}}`))
	f.wantLink(".config/app/app.conf", "dotfiles/app/config/me/app.conf")
	f.wantLink(".config/app/keys", "dotfiles/app/config/me/keys")
	f.wantLink(".app.conf", "dotfiles/app/config/me/app.conf")
	f.wantFile(".config/app/plugins/p", "mine")
	if _, err := os.Lstat(filepath.Join(f.home, ".config/app/.hidden")); err == nil {
		t.Error("linked a hidden file")
	}
}

// nvim's shape: the second link goes through the first.
func TestLinkThroughLink(t *testing.T) {
	f := newFixture(t)
	f.write("dotfiles/app/config/init.lua", "i")
	f.write("dotfiles/app/config/machines/me/m.lua", "m")
	f.write("dotfiles/app/config/machines/old/m.lua", "o")
	f.symlink(filepath.Join(f.dotfiles, "app/config/machines/old"), "dotfiles/app/config/plugins/machine")
	f.setup(f.dot(`{"hosts": "config/machines", "setup": {"config": [
		{"dst": "~/.config/app"},
		{"host": true, "dst": "~/.config/app/plugins/machine"}
	]}}`))
	f.wantLink("dotfiles/app/config/plugins/machine", "dotfiles/app/config/machines/me")
	f.wantFile(".config/app/plugins/machine/m.lua", "m")
}

func TestReplacesOnlyLinksIntoTheDotfiles(t *testing.T) {
	f := newFixture(t)
	f.write("dotfiles/app/config/a.conf", "a")
	d := f.dot(`{"setup": {"config": [{"src": "a.conf", "dst": "~/.a"}]}}`)

	f.symlink(filepath.Join(f.dotfiles, "app/dots/a.conf"), ".a") // dangling, but ours
	f.setup(d)
	f.wantLink(".a", "dotfiles/app/config/a.conf")
}

func TestConflicts(t *testing.T) {
	tests := []struct {
		name  string
		setup func(f *fixture)
		check func(f *fixture)
	}{
		{"real file", func(f *fixture) { f.write(".a", "mine") }, func(f *fixture) { f.wantFile(".a", "mine") }},
		{"real directory", func(f *fixture) { f.write(".a/x", "mine") }, func(f *fixture) { f.wantFile(".a/x", "mine") }},
		{"empty directory", func(f *fixture) { os.Mkdir(filepath.Join(f.home, ".a"), 0o755) }, func(f *fixture) {}},
		{"foreign symlink", func(f *fixture) { f.write("else", "mine"); f.symlink(filepath.Join(f.home, "else"), ".a") }, func(f *fixture) { f.wantLink(".a", "else") }},
		{"broken foreign symlink", func(f *fixture) { f.symlink(filepath.Join(f.home, "gone"), ".a") }, func(f *fixture) { f.wantLink(".a", "gone") }},
		{"similarly named directory isn't the dotfiles", func(f *fixture) { f.symlink(f.dotfiles+"-old/app/config/a.conf", ".a") }, func(f *fixture) { f.wantLink(".a", "dotfiles-old/app/config/a.conf") }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t)
			f.write("dotfiles/app/config/a.conf", "a")
			f.write("dotfiles/app/config/b.conf", "b")
			tt.setup(f)
			d := f.dot(`{"setup": {"config": [{"src": "b.conf", "dst": "~/.b"}, {"src": "a.conf", "dst": "~/.a"}]}}`)
			p := f.plan(d)
			if len(p.Conflicts()) != 1 {
				t.Fatalf("conflicts = %+v", p.Conflicts())
			}
			if err := p.Execute(f.env, &bytes.Buffer{}); err == nil {
				t.Error("executed a plan with conflicts")
			}
			tt.check(f)
			if _, err := os.Lstat(filepath.Join(f.home, ".b")); err == nil {
				t.Error("a blocked dot was partly set up")
			}

			f.env.Backup = true
			before, _ := os.Lstat(filepath.Join(f.home, ".a"))
			f.setup(d)
			f.wantLink(".a", "dotfiles/app/config/a.conf")
			after, err := os.Lstat(filepath.Join(f.home, ".a.bak"))
			if err != nil || !os.SameFile(before, after) {
				t.Errorf("not backed up: %v", err)
			}
		})
	}
}

func TestParentIsFile(t *testing.T) {
	f := newFixture(t)
	f.write("dotfiles/app/config/a.conf", "a")
	f.write(".config", "a file")
	f.env.Backup = true // mustn't help: what's in the way isn't at the destination
	if p := f.plan(f.dot(`{"setup": {"config": "~/.config/app"}}`)); len(p.Conflicts()) != 1 {
		t.Errorf("conflicts = %+v", p.Conflicts())
	}
	f.wantFile(".config", "a file")
}

// Going from one link for the whole directory to links inside a real one mustn't write into the
// dotfiles.
func TestParentLinkedToThisDotIsUnlinked(t *testing.T) {
	f := newFixture(t)
	f.write("dotfiles/app/config/me/a.conf", "a")
	f.symlink(filepath.Join(f.dotfiles, "app/config/me"), ".config/app")
	f.setup(f.dot(`{"hosts": "config", "setup": {"config": [{"host": true, "contents": true, "dst": "~/.config/app"}]}}`))
	if info, err := os.Lstat(filepath.Join(f.home, ".config/app")); err != nil || !info.IsDir() {
		t.Errorf(".config/app isn't a real directory: %v %v", info, err)
	}
	f.wantLink(".config/app/a.conf", "dotfiles/app/config/me/a.conf")
	f.wantFile("dotfiles/app/config/me/a.conf", "a")
}

func TestParentLinkedElsewhereInDotfilesIsAnError(t *testing.T) {
	f := newFixture(t)
	f.write("dotfiles/app/config/a.conf", "a")
	f.write("dotfiles/everything/x", "x")
	f.symlink(filepath.Join(f.dotfiles, "everything"), ".config")
	_, err := NewPlan(f.dot(`{"setup": {"config": "~/.config/app"}}`), f.env)
	if err == nil || !strings.Contains(err.Error(), "would end up inside the dotfiles") {
		t.Errorf("err = %v", err)
	}
	f.wantLink(".config", "dotfiles/everything")
}

func TestChangedSincePlan(t *testing.T) {
	f := newFixture(t)
	f.write("dotfiles/app/config/a.conf", "a")
	p := f.plan(f.dot(`{"setup": {"config": [{"src": "a.conf", "dst": "~/.a"}]}}`))
	f.write(".a", "appeared")
	if err := p.Execute(f.env, &bytes.Buffer{}); err == nil {
		t.Error("overwrote a file that appeared after planning")
	}
	f.wantFile(".a", "appeared")
}

func TestBadEntries(t *testing.T) {
	tests := []struct{ name, json, want string }{
		{"missing source", `{"setup": {"config": [{"src": "nope", "dst": "~/.a"}]}}`, "source missing"},
		{"same destination", `{"setup": {"config": [{"src": "a", "dst": "~/.a"}, {"src": "b", "dst": "~/.a"}]}}`, "two config entries"},
		{"contents of a file", `{"setup": {"config": [{"src": "a", "dst": "~/x", "contents": true}]}}`, "isn't a directory"},
		{"its own source", `{"setup": {"config": [{"dst": "~/dotfiles/app/config"}]}}`, "its own source"},
		{"no host config", `{"hosts": "config", "setup": {"config": [{"host": true, "dst": "~/.a"}]}}`, "no config for host"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t)
			f.write("dotfiles/app/config/a", "a")
			f.write("dotfiles/app/config/b", "b")
			_, err := NewPlan(f.dot(tt.json), f.env)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("err = %v, want %q", err, tt.want)
			}
		})
	}
}

type fakePrompter struct{ action hostdir.Action }

func (p fakePrompter) ChooseBase(string, []string) (string, error) { return "other", nil }
func (p fakePrompter) ChooseAction(string, string) (hostdir.Action, error) {
	return p.action, nil
}

func TestHostChoices(t *testing.T) {
	const json = `{"hosts": "config", "setup": {"config": [{"host": true, "contents": true, "dst": "~/.config/app"}]}}`
	t.Run("fallback", func(t *testing.T) {
		f := newFixture(t)
		f.write("dotfiles/app/config/other/a.conf", "a")
		f.env.HostFallback = "other"
		f.setup(f.dot(json))
		f.wantLink(".config/app/a.conf", "dotfiles/app/config/other/a.conf")
	})
	t.Run("use", func(t *testing.T) {
		f := newFixture(t)
		f.write("dotfiles/app/config/other/a.conf", "a")
		f.env.Prompter = fakePrompter{hostdir.Use}
		f.setup(f.dot(json))
		f.wantLink(".config/app/a.conf", "dotfiles/app/config/other/a.conf")
	})
	t.Run("copy happens only when executed", func(t *testing.T) {
		f := newFixture(t)
		f.write("dotfiles/app/config/other/a.conf", "a")
		f.env.Prompter = fakePrompter{hostdir.Copy}
		d := f.dot(json)
		f.plan(d)
		if _, err := os.Stat(filepath.Join(f.dotfiles, "app/config/me")); err == nil {
			t.Fatal("planning copied the host config")
		}
		f.setup(d)
		f.wantLink(".config/app/a.conf", "dotfiles/app/config/me/a.conf")
		f.wantFile("dotfiles/app/config/me/a.conf", "a")
	})
}

func TestDependencies(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git isn't installed")
	}
	f := newFixture(t)
	repo := filepath.Join(f.home, "repo")
	for _, args := range [][]string{{"init", "-q", repo}, {"-C", repo, "-c", "user.name=t", "-c", "user.email=t", "commit", "-q", "--allow-empty", "-m", "x"}} {
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
	d := f.dot(`{"setup": {"dependencies": [{"git": "` + repo + `", "dst": "~/.plugins/dep"}]}}`)
	f.setup(d)
	if _, err := os.Stat(filepath.Join(f.home, ".plugins/dep/.git")); err != nil {
		t.Error("not cloned")
	}
	// Once there, it's left alone, whatever it is.
	os.RemoveAll(filepath.Join(f.home, ".plugins/dep"))
	f.write(".plugins/dep/mine", "mine")
	f.setup(d)
	f.wantFile(".plugins/dep/mine", "mine")
	// A file in the way is a conflict.
	os.RemoveAll(filepath.Join(f.home, ".plugins/dep"))
	f.write(".plugins/dep", "mine")
	if p := f.plan(d); len(p.Conflicts()) != 1 {
		t.Errorf("conflicts = %+v", p.Conflicts())
	}
}

func TestScript(t *testing.T) {
	f := newFixture(t)
	f.write("dotfiles/app/config/me/a.conf", "a")
	f.write("dotfiles/app/scripts/setup.sh", "#!/bin/bash\necho \"$PWD|$POLKA_HOST|$POLKA_HOST_DIR|$POLKA_DOTFILES\" > out; cat ~/.config/app/a.conf 2>/dev/null; test -L "+f.home+"/.config/app\n")
	f.setup(f.dot(`{"hosts": "config", "setup": {"config": "~/.config/app", "script": "scripts/setup.sh"}}`))
	root := filepath.Join(f.dotfiles, "app")
	f.wantFile("dotfiles/app/out", strings.Join([]string{root, "me", root + "/config/me", f.dotfiles}, "|")+"\n")
}

func TestScriptFailsAndEmpty(t *testing.T) {
	f := newFixture(t)
	f.write("dotfiles/app/scripts/setup.sh", "exit 3\n")
	p := f.plan(f.dot(`{"setup": "scripts/setup.sh"}`))
	if err := p.Execute(f.env, &bytes.Buffer{}); err == nil {
		t.Error("a failing script isn't an error")
	}
	f.write("dotfiles/app/scripts/setup.sh", "#!/bin/bash\n#\n# TODO\n")
	p = f.plan(f.dot(`{"setup": "scripts/setup.sh"}`))
	if len(p.Pending()) != 0 || len(p.Notes) != 1 {
		t.Errorf("empty script: steps %+v, notes %v", p.Pending(), p.Notes)
	}
}

// On a fresh machine nothing is at ~/.config/app yet, but a link inside it will land in the
// dotfiles, where something real is in the way. That has to show up in the plan.
func TestLinkThroughLinkConflict(t *testing.T) {
	f := newFixture(t)
	f.write("dotfiles/app/config/machines/me/m.lua", "m")
	f.write("dotfiles/app/config/plugins/machine/mine", "mine")
	p := f.plan(f.dot(`{"hosts": "config/machines", "setup": {"config": [
		{"dst": "~/.config/app"},
		{"host": true, "dst": "~/.config/app/plugins/machine"}
	]}}`))
	if len(p.Conflicts()) != 1 {
		t.Errorf("conflicts = %+v", p.Conflicts())
	}
	f.wantFile("dotfiles/app/config/plugins/machine/mine", "mine")
}
