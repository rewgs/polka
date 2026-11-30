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

func TestChoose(t *testing.T) {
	tests := []struct {
		name            string
		saved, fallback string
		p               *fakePrompter
		host            string
		want            Choice
		err             string
	}{
		{"own config wins", "rewgs-arch", "rewgs-arch", nil, "rewgs-x1c11", Choice{Host: "rewgs-x1c11"}, ""},
		{"saved before fallback", "rewgs-arch", "rewgs-x1c11", nil, "new", Choice{Host: "rewgs-arch"}, ""},
		{"saved is gone", "gone", "rewgs-x1c11", nil, "new", Choice{Host: "rewgs-x1c11"}, ""},
		{"fallback has none: not asking", "", "gone", nil, "new", Choice{}, "no config for host"},
		{"use", "", "", &fakePrompter{base: "rewgs-arch", action: Use}, "new", Choice{Host: "rewgs-arch", Asked: true}, ""},
		{"copy", "", "", &fakePrompter{base: "rewgs-arch", action: Copy}, "new", Choice{Host: "new", CopyFrom: "rewgs-arch", Asked: true}, ""},
		{"invalid answer", "", "", &fakePrompter{base: "common"}, "new", Choice{}, `invalid choice "common"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := makeHostsDir(t)
			var p Prompter
			if tt.p != nil {
				p = tt.p
			}
			got, err := Choose(root, tt.host, tt.saved, tt.fallback, p)
			if got != tt.want {
				t.Errorf("Choose = %+v, want %+v", got, tt.want)
			}
			if (err == nil) != (tt.err == "") || err != nil && !strings.Contains(err.Error(), tt.err) {
				t.Errorf("err = %v, want %q", err, tt.err)
			}
			if _, err := os.Lstat(filepath.Join(root, "new")); err == nil {
				t.Error("Choose copied something")
			}
		})
	}
}

func TestCopyDir(t *testing.T) {
	root := makeHostsDir(t)
	dst := filepath.Join(root, "new")
	if err := CopyDir(filepath.Join(root, "rewgs-arch"), dst); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(filepath.Join(dst, "run.sh")); err != nil || info.Mode().Perm() != 0o755 {
		t.Errorf("run.sh: %v, %v", info, err)
	}
	if link, _ := os.Readlink(filepath.Join(dst, "common")); link != "../common" {
		t.Errorf("common link = %q", link)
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

func TestTerminalPrompterNamesTheDot(t *testing.T) {
	var out bytes.Buffer
	p := NewTerminalPrompter(strings.NewReader("1\n"), &out)
	p.Dot = "kitty"
	if _, err := p.ChooseBase("new", []string{"a"}); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(out.String(), `kitty: No config found for host "new"`) {
		t.Errorf("prompt = %q", out.String())
	}
}
