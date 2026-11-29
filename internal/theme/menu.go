package theme

import (
	"bytes"
	"errors"
	"os/exec"
	"strings"
)

// DefaultMenuCommand is the dmenu-style command `polka theme menu` uses by default.
const DefaultMenuCommand = "fuzzel --dmenu --prompt 'theme: '"

// ToggleItem is the menu item that applies the next theme instead of a named one.
const ToggleItem = "toggle"

const currentMarker = " (current)"

// MenuItems returns the menu's items: each theme (the current one marked), then ToggleItem.
func MenuItems(themes []string, current string) []string {
	var items []string
	for _, name := range themes {
		if name == current {
			name += currentMarker
		}
		items = append(items, name)
	}
	return append(items, ToggleItem)
}

// ParseChoice turns a chosen menu item back into a theme name (or ToggleItem). Returns "" for
// no choice.
func ParseChoice(choice string) string {
	return strings.TrimSuffix(strings.TrimSpace(choice), currentMarker)
}

// RunMenu shows items with a dmenu-style command: one that reads items from stdin, one per
// line, and prints the chosen one (fuzzel --dmenu, rofi -dmenu, wofi --dmenu, tofi, bemenu,
// ...). The command runs with sh. Returns "" if nothing was chosen (the menu was dismissed).
func RunMenu(command string, items []string) (string, error) {
	cmd := exec.Command("sh", "-c", command)
	cmd.Stdin = strings.NewReader(strings.Join(items, "\n") + "\n")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()

	choice := strings.TrimSpace(stdout.String())
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 && choice == "" {
		// dmenu-style menus (fuzzel, rofi, dmenu, ...) exit 1 with no output when dismissed.
		return "", nil
	}
	if err != nil {
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return "", errors.New(msg)
		}
		return "", err
	}
	return choice, nil
}

// Notify shows a desktop notification if notify-send is available, for errors that would
// otherwise vanish when polka runs from a launcher (no terminal). Best effort: failures are
// ignored.
func Notify(summary, body string) {
	if path, err := exec.LookPath("notify-send"); err == nil {
		_ = exec.Command(path, "--app-name=polka", summary, body).Run()
	}
}
