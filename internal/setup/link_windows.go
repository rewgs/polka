package setup

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// fallbackLink is for Windows without Developer Mode or elevation, where symlinks aren't allowed:
// a junction for a directory, a hard link for a file.
func fallbackLink(src, dst string) error {
	info, err := os.Stat(src)
	if err != nil {
		return err
	}
	if _, err := os.Readlink(dst); err == nil {
		if err := os.Remove(dst); err != nil {
			return err
		}
	}
	if !info.IsDir() {
		return os.Link(src, dst)
	}
	out, err := exec.Command("cmd", "/c", "mklink", "/J", dst, src).CombinedOutput()
	if err != nil {
		return fmt.Errorf("junction: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}
