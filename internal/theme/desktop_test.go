package theme

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestNewDesktopEntry(t *testing.T) {
	e := NewDesktopEntry(DesktopOptions{
		Word:        "theme",
		Exe:         "/home/me/.local/bin/polka",
		DotfilesDir: "/home/me/my dotfiles",
	})
	if e.File != "polka-theme.desktop" {
		t.Errorf("file = %q", e.File)
	}
	for _, line := range []string{
		"Name=theme",
		`Exec=/home/me/.local/bin/polka theme --dotfiles "/home/me/my dotfiles" menu --menu "fuzzel --dmenu --prompt 'theme: '"`,
		"Keywords=polka;colors;colorscheme;",
		"X-Polka-Generated=true",
	} {
		if !strings.Contains(e.Contents, line+"\n") {
			t.Errorf("entry missing %q:\n%s", line, e.Contents)
		}
	}

	e = NewDesktopEntry(DesktopOptions{Word: "look", Exe: "/bin/polka", DotfilesDir: "/dots", Menu: "rofi -dmenu"})
	if !strings.Contains(e.Contents, "Keywords=theme;polka;colors;colorscheme;\n") ||
		!strings.Contains(e.Contents, "Name=look\n") || !strings.Contains(e.Contents, ` menu --menu "rofi -dmenu"`+"\n") {
		t.Errorf("custom word/menu:\n%s", e.Contents)
	}
}

func TestExecArg(t *testing.T) {
	tests := map[string]string{
		"plain":      "plain",
		"/a/b-c_d.e": "/a/b-c_d.e",
		"has space":  `"has space"`,
		`a"b`:        `"a\"b"`,
		"a$b":        `"a\$b"`,
		`a\b`:        `"a\\b"`,
		"100%":       "100%%",
		"":           `""`,
	}
	for in, want := range tests {
		if got := execArg(in); got != want {
			t.Errorf("execArg(%q) = %q, want %q", in, got, want)
		}
	}
	// The Exec value as a whole is then escaped as a string value, doubling backslashes.
	if got := escapeValue(execArg(`a\b`)); got != `"a\\\\b"` {
		t.Errorf("escaped = %q", got)
	}
}

func TestWriteDesktopEntries(t *testing.T) {
	dir := t.TempDir()
	write := func(name, contents string) {
		os.WriteFile(filepath.Join(dir, name), []byte(contents), 0o644)
	}
	// Per-theme entries from an older polka: should be replaced.
	write("polka-theme-onedark.desktop", "[Desktop Entry]\nName=theme: onedark\nX-Polka-Generated=true\n")
	// Not ours: same prefix, but no X-Polka-Generated marker. Must survive.
	write("polka-theme-mine.desktop", "[Desktop Entry]\nName=mine\n")

	entry := NewDesktopEntry(DesktopOptions{Word: "theme", Exe: "/bin/polka", DotfilesDir: "/dots"})
	if _, err := WriteDesktopEntries(dir, []DesktopEntry{entry}); err != nil {
		t.Fatal(err)
	}
	names := func() []string {
		entries, _ := os.ReadDir(dir)
		var out []string
		for _, e := range entries {
			out = append(out, e.Name())
		}
		return out
	}
	if got, want := names(), []string{"polka-theme-mine.desktop", "polka-theme.desktop"}; !slices.Equal(got, want) {
		t.Errorf("dir = %v, want %v", got, want)
	}

	if err := RemoveDesktopEntries(dir); err != nil {
		t.Fatal(err)
	}
	if got := names(); !slices.Equal(got, []string{"polka-theme-mine.desktop"}) {
		t.Errorf("after remove: %v, want only the file polka didn't write", got)
	}
}

func TestDefaultDesktopDir(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", "")
	if got := DefaultDesktopDir("/home/me"); got != "/home/me/.local/share/applications" {
		t.Errorf("got %q", got)
	}
	t.Setenv("XDG_DATA_HOME", "/data")
	if got := DefaultDesktopDir("/home/me"); got != "/data/applications" {
		t.Errorf("got %q", got)
	}
}
