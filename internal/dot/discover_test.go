package dot

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func tree(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for rel, contents := range files {
		path := filepath.Join(root, rel)
		os.MkdirAll(filepath.Dir(path), 0o755)
		if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func paths(dots []Loaded) []string {
	var out []string
	for _, d := range dots {
		out = append(out, d.Path)
	}
	return out
}

func TestDiscover(t *testing.T) {
	root := tree(t, map[string]string{
		"dot.json":                      `{"name": "the dotfiles themselves"}`,
		".git/HEAD":                     "",
		"kitty/dot.json":                `{}`,
		"kitty/config/sub/dot.json":     `{}`, // inside a Dot
		"shells/zsh/dot.json":           `{}`,
		"shells/bash/dot.json":          `{}`,
		"shells/common/env.sh":          "",
		"a/b/c/deep/dot.json":           `{}`,
		".hidden/x/dot.json":            `{}`,
		"shells/.hidden/dot.json":       `{}`,
		"vendored/.git/HEAD":            "",
		"vendored/dot.json":             `{}`,
		"vendored/inner/dot.json":       `{}`,
		"submodule/.git":                "gitdir: elsewhere",
		"submodule/inner/dot.json":      `{}`,
		"broken/dot.json":               `{"nmae": "x"}`,
		"broken/inner/dot.json":         `{}`, // a broken Dot is still a Dot
		"not-a-dot/dot.json/readme.txt": "",
	})
	if err := os.Symlink(filepath.Join(root, "a"), filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(root, filepath.Join(root, "shells", "loop")); err != nil {
		t.Fatal(err)
	}

	dots, errs := Discover(root)
	if got, want := paths(dots), []string{"a/b/c/deep", "kitty", "shells/bash", "shells/zsh"}; !slices.Equal(got, want) {
		t.Errorf("dots = %v, want %v", got, want)
	}
	if len(errs) != 1 || !strings.Contains(errs[0].Error(), `unknown field "nmae"`) {
		t.Errorf("errs = %v, want only broken's", errs)
	}
	for _, d := range dots {
		if d.Config.Name != filepath.Base(d.Path) || d.Root != filepath.Join(root, d.Path) {
			t.Errorf("%+v", d)
		}
	}
}

// The dotfiles directory itself may be a symlink, and links must keep pointing at it as given.
func TestDiscoverSymlinkedRoot(t *testing.T) {
	root := tree(t, map[string]string{"shells/zsh/dot.json": `{}`})
	link := filepath.Join(t.TempDir(), "dotfiles")
	if err := os.Symlink(root, link); err != nil {
		t.Fatal(err)
	}
	dots, errs := Discover(link)
	if len(errs) > 0 || len(dots) != 1 || dots[0].Root != filepath.Join(link, "shells/zsh") {
		t.Errorf("dots = %+v, errs = %v", dots, errs)
	}
}

func TestDiscoverDuplicateNames(t *testing.T) {
	root := tree(t, map[string]string{
		"shells/zsh/dot.json": `{}`,
		"old/zsh/dot.json":    `{}`,
		"other/dot.json":      `{"name": "zsh"}`,
		"kitty/dot.json":      `{}`,
	})
	dots, errs := Discover(root)
	if got := paths(dots); !slices.Equal(got, []string{"kitty"}) {
		t.Errorf("dots = %v, want none of the ones sharing a name", got)
	}
	if len(errs) != 1 {
		t.Fatalf("errs = %v, want one", errs)
	}
	for _, path := range []string{"shells/zsh", "old/zsh", "other"} {
		if !strings.Contains(errs[0].Error(), path) {
			t.Errorf("error doesn't mention %s: %v", path, errs[0])
		}
	}
}

func TestDiscoverMissingDir(t *testing.T) {
	if dots, errs := Discover(filepath.Join(t.TempDir(), "nope")); len(dots) != 0 || len(errs) != 1 {
		t.Errorf("dots = %v, errs = %v", dots, errs)
	}
}

func TestFind(t *testing.T) {
	root := tree(t, map[string]string{
		"nvim/dot.json":       `{"name": "neovim"}`,
		"shells/zsh/dot.json": `{}`,
		"a/same/dot.json":     `{"name": "one"}`,
		"b/same/dot.json":     `{"name": "two"}`,
		"c/dot.json":          `{"name": "nvim"}`, // another Dot's directory name
	})
	dots, errs := Discover(root)
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	for ref, want := range map[string]string{
		"neovim": "nvim", "nvim": "c", "zsh": "shells/zsh", "shells/zsh": "shells/zsh", "shells/zsh/": "shells/zsh",
		"./shells/zsh": "shells/zsh", "one": "a/same", "b/same": "b/same",
	} {
		if d, err := Find(dots, ref); err != nil || d.Path != want {
			t.Errorf("Find(%q) = %q, %v; want %q", ref, d.Path, err, want)
		}
	}
	if _, err := Find(dots, "same"); err == nil || !strings.Contains(err.Error(), "a/same, b/same") {
		t.Errorf("ambiguous: %v", err)
	}
	for _, ref := range []string{"nope", "shells", "", "."} {
		if _, err := Find(dots, ref); !errors.Is(err, ErrNotFound) {
			t.Errorf("Find(%q): %v, want ErrNotFound", ref, err)
		}
	}
}
