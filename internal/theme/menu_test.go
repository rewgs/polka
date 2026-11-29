package theme

import (
	"slices"
	"strings"
	"testing"
)

func TestMenuItems(t *testing.T) {
	got := MenuItems([]string{"onedark", "gruvbox-material"}, "gruvbox-material")
	want := []string{"onedark", "gruvbox-material (current)", "toggle"}
	if !slices.Equal(got, want) {
		t.Errorf("MenuItems = %v, want %v", got, want)
	}
	for _, item := range got {
		if parsed := ParseChoice(item); strings.Contains(parsed, "(") {
			t.Errorf("ParseChoice(%q) = %q", item, parsed)
		}
	}
	if ParseChoice("gruvbox-material (current)\n") != "gruvbox-material" || ParseChoice("") != "" {
		t.Error("ParseChoice")
	}
}

func TestRunMenu(t *testing.T) {
	items := []string{"onedark", "gruvbox-material", "toggle"}
	tests := []struct {
		name    string
		command string
		want    string
		wantErr string
	}{
		{"picks an item", "sed -n 2p", "gruvbox-material", ""},
		{"sees every item", "tail -n1", "toggle", ""},
		{"dismissed (exit 1, no output)", "exit 1", "", ""},
		{"menu fails", "echo boom >&2; exit 2", "", "boom"},
		{"menu not installed", "no-such-menu-command-polka", "", "not found"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := RunMenu(tt.command, items)
			if got != tt.want {
				t.Errorf("choice = %q, want %q", got, tt.want)
			}
			if tt.wantErr == "" && err != nil {
				t.Errorf("err = %v", err)
			}
			if tt.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tt.wantErr)) {
				t.Errorf("err = %v, want it to contain %q", err, tt.wantErr)
			}
		})
	}
}
