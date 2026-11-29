package hostdir

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// makeHostsDir builds a hosts dir shaped like a real Dot's:
//
//	common/theme.lua
//	themes/onedark.lua
//	rewgs-arch/init.lua
//	rewgs-arch/run.sh          (executable)
//	rewgs-arch/common -> ../common
//	rewgs-x1c11/init.lua
//	.hidden/
//	README.md
func makeHostsDir(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	write := func(rel, contents string, mode os.FileMode) {
		path := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(contents), mode); err != nil {
			t.Fatal(err)
		}
	}
	write("common/theme.lua", "common", 0o644)
	write("themes/onedark.lua", "theme", 0o644)
	write("rewgs-arch/init.lua", "arch", 0o644)
	write("rewgs-arch/run.sh", "#!/bin/sh", 0o755)
	write("rewgs-x1c11/init.lua", "x1c11", 0o644)
	write("README.md", "readme", 0o644)
	if err := os.Mkdir(filepath.Join(root, ".hidden"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../common", filepath.Join(root, "rewgs-arch", "common")); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestList(t *testing.T) {
	got, err := List(makeHostsDir(t))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"rewgs-arch", "rewgs-x1c11"}
	if !slices.Equal(got, want) {
		t.Errorf("List = %v, want %v", got, want)
	}
}

func TestFind(t *testing.T) {
	root := makeHostsDir(t)
	path, err := Find(root, "rewgs-x1c11")
	if err != nil || path != filepath.Join(root, "rewgs-x1c11") {
		t.Errorf("Find(rewgs-x1c11) = %q, %v", path, err)
	}
	if _, err := Find(root, "rewgs-new"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Find(rewgs-new) err = %v, want ErrNotFound", err)
	}
	if _, err := Find(root, "README.md"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Find(README.md) err = %v, want ErrNotFound (not a directory)", err)
	}
}

// fakePrompter answers with fixed values and records what it was asked.
type fakePrompter struct {
	base       string
	action     Action
	candidates []string
	asked      bool
}

func (f *fakePrompter) ChooseBase(host string, candidates []string) (string, error) {
	f.asked = true
	f.candidates = candidates
	return f.base, nil
}

func (f *fakePrompter) ChooseAction(base, host string) (Action, error) {
	return f.action, nil
}

func TestResolveExisting(t *testing.T) {
	root := makeHostsDir(t)
	p := &fakePrompter{}
	r, err := Resolve(root, "rewgs-x1c11", p)
	if err != nil {
		t.Fatal(err)
	}
	if p.asked {
		t.Error("asked a question for a host that has a config")
	}
	if r != (Result{Host: "rewgs-x1c11", Path: filepath.Join(root, "rewgs-x1c11")}) {
		t.Errorf("Resolve = %+v", r)
	}
}

func TestResolveUse(t *testing.T) {
	root := makeHostsDir(t)
	p := &fakePrompter{base: "rewgs-arch", action: Use}
	r, err := Resolve(root, "rewgs-new", p)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(p.candidates, []string{"rewgs-arch", "rewgs-x1c11"}) {
		t.Errorf("candidates = %v", p.candidates)
	}
	if r != (Result{Host: "rewgs-arch", Path: filepath.Join(root, "rewgs-arch")}) {
		t.Errorf("Resolve = %+v", r)
	}
	if _, err := os.Lstat(filepath.Join(root, "rewgs-new")); err == nil {
		t.Error("Use created a directory")
	}
}

func TestResolveCopy(t *testing.T) {
	root := makeHostsDir(t)
	r, err := Resolve(root, "rewgs-new", &fakePrompter{base: "rewgs-arch", action: Copy})
	if err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(root, "rewgs-new")
	if r != (Result{Host: "rewgs-new", Path: dst, Copied: true}) {
		t.Errorf("Resolve = %+v", r)
	}

	data, err := os.ReadFile(filepath.Join(dst, "init.lua"))
	if err != nil || string(data) != "arch" {
		t.Errorf("init.lua = %q, %v", data, err)
	}
	info, err := os.Stat(filepath.Join(dst, "run.sh"))
	if err != nil || info.Mode().Perm() != 0o755 {
		t.Errorf("run.sh mode = %v, %v; want 0755", info.Mode().Perm(), err)
	}
	link, err := os.Readlink(filepath.Join(dst, "common"))
	if err != nil || link != "../common" {
		t.Errorf("common link = %q, %v; want ../common", link, err)
	}
	// The relative link still resolves from the copy.
	data, err = os.ReadFile(filepath.Join(dst, "common", "theme.lua"))
	if err != nil || string(data) != "common" {
		t.Errorf("common/theme.lua via link = %q, %v", data, err)
	}
}

func TestResolveInvalidChoice(t *testing.T) {
	_, err := Resolve(makeHostsDir(t), "rewgs-new", &fakePrompter{base: "common"})
	if err == nil || !strings.Contains(err.Error(), `invalid choice "common"`) {
		t.Errorf("err = %v", err)
	}
}

func TestResolveNoHosts(t *testing.T) {
	_, err := Resolve(t.TempDir(), "rewgs-new", &fakePrompter{})
	if err == nil || !strings.Contains(err.Error(), "no host configs") {
		t.Errorf("err = %v", err)
	}
}

func TestCopyDirRefusesExisting(t *testing.T) {
	root := makeHostsDir(t)
	err := CopyDir(filepath.Join(root, "rewgs-arch"), filepath.Join(root, "rewgs-x1c11"))
	if err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Errorf("err = %v", err)
	}
}

func TestTerminalPrompter(t *testing.T) {
	candidates := []string{"rewgs-arch", "rewgs-x1c11"}

	tests := []struct {
		name  string
		input string
		base  string
		act   Action
	}{
		{"by number", "2\ncopy\n", "rewgs-x1c11", Copy},
		{"by name", "rewgs-arch\nuse\n", "rewgs-arch", Use},
		{"re-asks after invalid answers", "9\nnope\n1\nmaybe\nc\n", "rewgs-arch", Copy},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			p := NewTerminalPrompter(strings.NewReader(tt.input), &out)
			base, err := p.ChooseBase("rewgs-new", candidates)
			if err != nil || base != tt.base {
				t.Fatalf("ChooseBase = %q, %v; want %q", base, err, tt.base)
			}
			act, err := p.ChooseAction(base, "rewgs-new")
			if err != nil || act != tt.act {
				t.Fatalf("ChooseAction = %v, %v; want %v", act, err, tt.act)
			}
		})
	}

	t.Run("input ends", func(t *testing.T) {
		p := NewTerminalPrompter(strings.NewReader("9\n"), &bytes.Buffer{})
		if _, err := p.ChooseBase("rewgs-new", candidates); err == nil {
			t.Error("no error")
		}
	})
}
