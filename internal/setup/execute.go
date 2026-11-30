package setup

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/rewgs/polka/internal/hostdir"
	"github.com/rewgs/polka/internal/state"
)

// Describe says what a step does, with the home directory shortened to ~.
func (s Step) Describe(home string) string {
	short := func(path string) string {
		if rest, ok := strings.CutPrefix(path, home+string(filepath.Separator)); ok && home != "" {
			return "~/" + filepath.ToSlash(rest)
		}
		return path
	}
	if s.Status == Conflict {
		if s.Kind == Clone {
			return fmt.Sprintf("CONFLICT %s is in the way (%s)", short(s.Dst), s.Why)
		}
		return fmt.Sprintf("CONFLICT %s is in the way (%s); won't link it to %s", short(s.Dst), s.Why, short(s.Src))
	}
	switch s.Kind {
	case CopyHost:
		return fmt.Sprintf("copy %s to %s", short(s.Src), short(s.Dst))
	case Unlink:
		return fmt.Sprintf("unlink %s (it becomes a real directory)", short(s.Dst))
	case Backup:
		return fmt.Sprintf("rename %s to %s", short(s.Dst), short(s.Src))
	case Link:
		verb := "link"
		if s.Status == Replace {
			verb = "relink"
		}
		return fmt.Sprintf("%s %s -> %s", verb, short(s.Dst), short(s.Src))
	case Clone:
		return fmt.Sprintf("clone %s to %s", s.Src, short(s.Dst))
	case RunScript:
		return fmt.Sprintf("run %s", short(s.Src))
	}
	return "unknown step"
}

// Execute carries out the plan, stopping at the first error. Steps are checked again right before
// they run, in case something changed since the plan was made. Scripts' output goes to out.
func (p *Plan) Execute(env Env, out io.Writer) error {
	if len(p.Conflicts()) > 0 {
		return errors.New("has conflicts")
	}
	for _, s := range p.Pending() {
		if err := p.run(s, env, out); err != nil {
			return err
		}
	}
	return nil
}

func (p *Plan) run(s Step, env Env, out io.Writer) error {
	switch s.Kind {
	case CopyHost:
		return hostdir.CopyDir(s.Src, s.Dst)

	case Unlink:
		target, err := os.Readlink(s.Dst)
		if err != nil || !ours(s.Dst, target, p.Dot.Root) {
			return fmt.Errorf("%s changed since the plan was made", s.Dst)
		}
		return os.Remove(s.Dst)

	case Backup:
		if _, err := os.Lstat(s.Src); err == nil {
			return fmt.Errorf("backup %s already exists", s.Src)
		}
		return os.Rename(s.Dst, s.Src)

	case Link:
		status, why := linkStatus(s.Src, s.Dst, env.DotfilesDir)
		switch status {
		case Done:
			return nil
		case Conflict:
			return fmt.Errorf("%s is in the way (%s)", s.Dst, why)
		}
		return makeLink(s.Src, s.Dst)

	case Clone:
		if err := os.MkdirAll(filepath.Dir(s.Dst), 0o755); err != nil {
			return err
		}
		cmd := exec.Command("git", "clone", "--quiet", "--", s.Src, s.Dst)
		cmd.Stdout, cmd.Stderr = out, out
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("cloning %s: %w", s.Src, err)
		}
		return nil

	case RunScript:
		cmd := scriptCommand(s.Src)
		cmd.Dir = p.Dot.Root
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, out, out
		cmd.Env = append(os.Environ(), "POLKA_DOTFILES="+env.DotfilesDir)
		if p.Choice.Host != "" {
			cmd.Env = append(cmd.Env,
				"POLKA_HOST="+p.Choice.Host,
				"POLKA_HOST_DIR="+filepath.Join(p.Dot.Root, filepath.FromSlash(p.Dot.Config.Hosts), p.Choice.Host))
		}
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("%s: %w", s.Src, err)
		}
		return nil
	}
	return errors.New("unknown step")
}

// scriptCommand runs a script by its extension where that's known, so it works whether or not
// the file is executable; otherwise directly.
func scriptCommand(path string) *exec.Cmd {
	switch filepath.Ext(path) {
	case ".ps1":
		return exec.Command("pwsh", "-NoProfile", "-File", path)
	case ".py":
		return exec.Command("python3", path)
	case ".sh":
		return exec.Command("bash", path)
	}
	return exec.Command(path)
}

// makeLink makes dst a symlink to src, replacing a symlink that's already there. Where symlinks
// need privileges the user doesn't have, fallbackLink may do something equivalent.
func makeLink(src, dst string) error {
	err := state.SymlinkAtomic(src, dst)
	if err == nil {
		return nil
	}
	if ferr := fallbackLink(src, dst); ferr != nil {
		return errors.Join(err, ferr)
	}
	return nil
}
