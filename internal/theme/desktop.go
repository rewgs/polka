package theme

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/rewgs/polka/internal/state"
)

// The desktop entry lets an app launcher (fuzzel, rofi, a desktop's app menu, ...) switch
// themes: one entry, named after a word (default "theme"), that opens a menu of themes (see
// menu.go).

// desktopFilePrefix starts the name of every desktop entry polka writes, so it can find and
// replace its own entries without touching anything else in the directory. (Older versions
// wrote one entry per theme, "polka-theme-<theme>.desktop"; those are cleaned up too.)
const desktopFilePrefix = "polka-theme"

// DesktopEntry is one .desktop file.
type DesktopEntry struct {
	// File is the file name, e.g. "polka-theme.desktop".
	File     string
	Contents string
}

// DesktopOptions configures NewDesktopEntry.
type DesktopOptions struct {
	// Word is the entry's name: what you type in the launcher.
	Word string
	// Exe is the absolute path of the polka binary the entry runs. Launchers often don't have
	// the shell's PATH, so it's always absolute.
	Exe string
	// DotfilesDir is passed as --dotfiles, since launchers often don't have $DOTFILES either.
	DotfilesDir string
	// Menu is the dmenu-style command the entry's menu uses (see RunMenu). Empty means
	// DefaultMenuCommand.
	Menu string
}

// NewDesktopEntry returns the entry that runs `polka theme menu`.
func NewDesktopEntry(o DesktopOptions) DesktopEntry {
	menu := o.Menu
	if menu == "" {
		menu = DefaultMenuCommand
	}
	return desktopEntry(
		desktopFilePrefix+".desktop",
		o.Word,
		"Switch the theme of every app (polka)",
		[]string{o.Exe, "theme", "--dotfiles", o.DotfilesDir, "menu", "--menu", menu},
		slices.DeleteFunc([]string{"theme", "polka", "colors", "colorscheme"}, func(k string) bool {
			return k == o.Word // the name is already searchable
		}),
	)
}

func desktopEntry(file, name, comment string, exec, keywords []string) DesktopEntry {
	var args []string
	for _, arg := range exec {
		args = append(args, execArg(arg))
	}
	var b strings.Builder
	b.WriteString("[Desktop Entry]\n")
	b.WriteString("Type=Application\n")
	b.WriteString("Name=" + escapeValue(name) + "\n")
	b.WriteString("Comment=" + escapeValue(comment) + "\n")
	b.WriteString("Exec=" + escapeValue(strings.Join(args, " ")) + "\n")
	b.WriteString("Icon=preferences-desktop-theme\n")
	b.WriteString("Terminal=false\n")
	b.WriteString("Categories=Settings;\n")
	b.WriteString("Keywords=" + strings.Join(keywords, ";") + ";\n")
	b.WriteString("X-Polka-Generated=true\n")
	return DesktopEntry{File: file, Contents: b.String()}
}

// execArg quotes one argument for a desktop entry's Exec key, per the Desktop Entry spec:
// arguments containing reserved characters are double-quoted, with ", `, $ and \ escaped by a
// backslash, and % (field codes) doubled.
func execArg(arg string) string {
	arg = strings.ReplaceAll(arg, "%", "%%")
	if arg != "" && !strings.ContainsAny(arg, " \t\n\"'\\><~|&;$*?#()`") {
		return arg
	}
	r := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "`", "\\`", `$`, `\$`)
	return `"` + r.Replace(arg) + `"`
}

// escapeValue escapes a string value for a desktop entry (backslashes, and characters that
// would end the line).
func escapeValue(s string) string {
	return strings.NewReplacer(`\`, `\\`, "\n", `\n`, "\t", `\t`, "\r", `\r`).Replace(s)
}

// WriteDesktopEntries replaces polka's entries in dir with entries; any other entries polka
// wrote before are deleted. Returns the paths written.
func WriteDesktopEntries(dir string, entries []DesktopEntry) ([]string, error) {
	if err := RemoveDesktopEntries(dir); err != nil {
		return nil, err
	}
	var written []string
	for _, e := range entries {
		path := filepath.Join(dir, e.File)
		if err := state.WriteFileAtomic(path, []byte(e.Contents)); err != nil {
			return written, err
		}
		written = append(written, path)
	}
	return written, nil
}

// RemoveDesktopEntries deletes the entries polka wrote in dir. Files that merely share
// the name prefix but weren't written by polka are left alone.
func RemoveDesktopEntries(dir string) error {
	paths, err := filepath.Glob(filepath.Join(dir, desktopFilePrefix+"*.desktop"))
	if err != nil {
		return err
	}
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if !strings.Contains(string(data), "\nX-Polka-Generated=true\n") {
			continue
		}
		if err := os.Remove(path); err != nil {
			return err
		}
	}
	return nil
}

// DefaultDesktopDir returns where user desktop entries go: $XDG_DATA_HOME/applications, or
// ~/.local/share/applications.
func DefaultDesktopDir(home string) string {
	if dir := os.Getenv("XDG_DATA_HOME"); dir != "" {
		return filepath.Join(dir, "applications")
	}
	return filepath.Join(home, ".local", "share", "applications")
}
