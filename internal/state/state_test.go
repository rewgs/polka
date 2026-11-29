package state

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCurrentTheme(t *testing.T) {
	dir := t.TempDir()
	if got, err := CurrentTheme(dir); got != "" || err != nil {
		t.Errorf("before any theme: %q, %v", got, err)
	}
	if err := SetCurrentTheme(dir, "gruvbox-material"); err != nil {
		t.Fatal(err)
	}
	if got, err := CurrentTheme(dir); got != "gruvbox-material" || err != nil {
		t.Errorf("CurrentTheme = %q, %v", got, err)
	}
}

func TestHostsRoundTrip(t *testing.T) {
	dir := t.TempDir()
	hosts, err := LoadHosts(dir)
	if err != nil || len(hosts) != 0 {
		t.Fatalf("LoadHosts with no file = %v, %v", hosts, err)
	}
	hosts["kitty"] = "rewgs-arch"
	hosts["btop"] = "rewgs-x1c11"
	if err := hosts.Save(dir); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(dir, "hosts.json"))
	want := "{\n    \"btop\": \"rewgs-x1c11\",\n    \"kitty\": \"rewgs-arch\"\n}\n"
	if string(data) != want {
		t.Errorf("hosts.json = %q, want %q", data, want)
	}
	loaded, err := LoadHosts(dir)
	if err != nil || loaded["kitty"] != "rewgs-arch" || loaded["btop"] != "rewgs-x1c11" {
		t.Errorf("LoadHosts = %v, %v", loaded, err)
	}
}

func TestEmptyFile(t *testing.T) {
	dir := t.TempDir()
	path, err := EmptyFile(dir)
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Size() != 0 || !info.Mode().IsRegular() {
		t.Errorf("empty file: %v, %v", info, err)
	}
	if _, err := EmptyFile(dir); err != nil {
		t.Errorf("second call: %v", err)
	}
}

func TestWriteFileAtomicReplacesSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	link := filepath.Join(dir, "link")
	os.WriteFile(target, []byte("original"), 0o644)
	os.Symlink(target, link)

	if err := WriteFileAtomic(link, []byte("new")); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(target); string(data) != "original" {
		t.Errorf("wrote through the link: target = %q", data)
	}
	info, _ := os.Lstat(link)
	if info.Mode()&os.ModeSymlink != 0 {
		t.Error("link is still a symlink")
	}
	if data, _ := os.ReadFile(link); string(data) != "new" {
		t.Errorf("link = %q", data)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 2 {
		t.Errorf("leftover temp files: %v", entries)
	}
}

func TestSymlinkAtomic(t *testing.T) {
	dir := t.TempDir()
	link := filepath.Join(dir, "sub", "base.conf")
	if err := SymlinkAtomic("/first", link); err != nil {
		t.Fatal(err)
	}
	if err := SymlinkAtomic("/second", link); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.Readlink(link); got != "/second" {
		t.Errorf("link -> %q", got)
	}
	// Replacing a regular file works too.
	file := filepath.Join(dir, "file")
	os.WriteFile(file, []byte("x"), 0o644)
	if err := SymlinkAtomic("/third", file); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.Readlink(file); got != "/third" {
		t.Errorf("file -> %q", got)
	}
}
