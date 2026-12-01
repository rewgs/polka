// Package setup puts Dots in place, as described by their dot.json files: links their config to
// where the application looks for it, fetches their dependencies, and runs their setup scripts.
//
// It works in two phases. NewPlan looks at the machine and decides what needs doing, changing
// nothing. Plan.Execute does it. Nothing that isn't a symlink into the dotfiles is ever replaced
// or deleted; anything else in the way is a conflict, and blocks the whole Dot (or, with
// Env.Backup, is renamed).
package setup

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/rewgs/polka/internal/dot"
	"github.com/rewgs/polka/internal/hostdir"
)

// Env is what planning needs to know about the machine.
type Env struct {
	DotfilesDir string
	Home        string
	GOOS        string
	Hostname    string

	// SavedHost and HostFallback are passed to hostdir.Choose. SavedHost is by Dot name.
	SavedHost    map[string]string
	HostFallback string
	// Prompter asks which host config to use. Nil means don't ask.
	Prompter hostdir.Prompter

	// Backup plans to rename whatever is in a link's way, instead of reporting a conflict.
	Backup bool
	// BackupSuffix is added to the names of backups.
	BackupSuffix string
}

// Kind is what a Step does.
type Kind int

const (
	CopyHost  Kind = iota // copy another host's config directory: Src to Dst
	Unlink                // remove Dst, a symlink into the dotfiles that's in a directory's place
	Backup                // rename Dst to Src
	Link                  // make Dst a symlink to Src
	Clone                 // git clone Src to Dst
	RunScript             // run Src
)

// Status is what a Step found.
type Status int

const (
	Done     Status = iota // nothing to do
	Create                 // nothing's there yet
	Replace                // a symlink into the dotfiles is there, pointing elsewhere
	Conflict               // something else is there
)

// Step is one thing a Plan does.
type Step struct {
	Kind   Kind
	Status Status
	Src    string
	Dst    string
	Why    string // for conflicts: what's there
}

// Plan is everything needed to set up one Dot.
type Plan struct {
	Dot    dot.Loaded
	Choice hostdir.Choice // zero if the Dot doesn't use a host config
	Steps  []Step
	Notes  []string
}

// Pending returns the steps that have something to do.
func (p *Plan) Pending() []Step {
	var steps []Step
	for _, s := range p.Steps {
		if s.Status != Done {
			steps = append(steps, s)
		}
	}
	return steps
}

// Conflicts returns the steps that are blocked.
func (p *Plan) Conflicts() []Step {
	var steps []Step
	for _, s := range p.Steps {
		if s.Status == Conflict {
			steps = append(steps, s)
		}
	}
	return steps
}

// ErrNothing is returned by NewPlan for a Dot with nothing to set up on this OS.
var ErrNothing = errors.New("nothing to set up")

// NewPlan works out how to set up d. It changes nothing, though it may ask which host's config
// to use.
func NewPlan(d dot.Loaded, env Env) (*Plan, error) {
	p := &planner{env: env, plan: &Plan{Dot: d}, links: map[string]string{}, removed: map[string]bool{}}
	c := d.Config

	if c.Setup == nil {
		return nil, ErrNothing
	}
	entries, _ := c.EntriesFor(env.GOOS)
	script, hasScript := c.Setup.Script.For(env.GOOS)
	if len(entries) == 0 && len(c.Setup.Dependencies) == 0 && !hasScript {
		return nil, fmt.Errorf("%w on %s", ErrNothing, env.GOOS)
	}
	if len(entries) == 0 && c.Setup.Config != nil && !hasScript {
		return nil, fmt.Errorf("%w on %s", ErrNothing, env.GOOS)
	}

	if c.Hosts != "" && (hasScript || usesHost(entries)) {
		hostsDir := filepath.Join(d.Root, filepath.FromSlash(c.Hosts))
		choice, err := hostdir.Choose(hostsDir, env.Hostname, env.SavedHost[c.Name], env.HostFallback, env.Prompter)
		// A script alone may not need a host config; entries do.
		if err != nil && usesHost(entries) {
			return nil, err
		}
		p.plan.Choice = choice
		if choice.CopyFrom != "" {
			p.add(Step{Kind: CopyHost, Status: Create, Src: choice.Path(hostsDir), Dst: filepath.Join(hostsDir, choice.Host)})
		}
	}

	for _, e := range entries {
		if err := p.entry(e); err != nil {
			return nil, err
		}
	}
	for _, dep := range c.Setup.Dependencies {
		p.dependency(dep)
	}
	if hasScript {
		if err := p.script(script); err != nil {
			return nil, err
		}
	}
	return p.plan, nil
}

func usesHost(entries []dot.Entry) bool {
	for _, e := range entries {
		if e.Host {
			return true
		}
	}
	return false
}

type planner struct {
	env     Env
	plan    *Plan
	links   map[string]string // planned links: dst to src
	removed map[string]bool   // planned Unlinks and Backups
}

func (p *planner) add(s Step) { p.plan.Steps = append(p.plan.Steps, s) }

func (p *planner) expand(path string) string {
	if path == "~" {
		return p.env.Home
	}
	if rest, ok := strings.CutPrefix(path, "~/"); ok {
		return filepath.Join(p.env.Home, filepath.FromSlash(rest))
	}
	return filepath.Clean(filepath.FromSlash(path))
}

func (p *planner) entry(e dot.Entry) error {
	d := p.plan.Dot
	// src is what links point at; read is where to look at it now. They differ while a host
	// config is still to be copied.
	src := filepath.Join(d.Root, "config")
	read := src
	if e.Host {
		hostsDir := filepath.Join(d.Root, filepath.FromSlash(d.Config.Hosts))
		src = filepath.Join(hostsDir, p.plan.Choice.Host)
		read = p.plan.Choice.Path(hostsDir)
	}
	src = filepath.Join(src, filepath.FromSlash(e.Src))
	read = filepath.Join(read, filepath.FromSlash(e.Src))
	dst := p.expand(e.Dst)

	info, err := os.Stat(read)
	if err != nil {
		return fmt.Errorf("config source missing: %s", read)
	}
	if !e.Contents {
		return p.link(src, dst)
	}
	if !info.IsDir() {
		return fmt.Errorf("config source isn't a directory: %s", read)
	}
	items, err := os.ReadDir(read)
	if err != nil {
		return err
	}
	for _, item := range items {
		if strings.HasPrefix(item.Name(), ".") {
			continue
		}
		if err := p.link(filepath.Join(src, item.Name()), filepath.Join(dst, item.Name())); err != nil {
			return err
		}
	}
	return nil
}

func (p *planner) link(src, dst string) error {
	if other, ok := p.links[dst]; ok {
		return fmt.Errorf("two config entries want %s: %s and %s", dst, other, src)
	}
	if err := p.clearAncestors(dst); err != nil {
		return err
	}
	if at, _ := p.physical(dst); at == src {
		return fmt.Errorf("%s is its own source", dst)
	}
	p.links[dst] = src

	status, why := p.status(src, dst)
	if status == Conflict && p.env.Backup && why != whyParent {
		p.backup(dst)
		status, why = Create, ""
	}
	p.add(Step{Kind: Link, Status: status, Src: src, Dst: dst, Why: why})
	return nil
}

// clearAncestors plans the removal of a symlink into this Dot where one of dst's parent
// directories should be (e.g. ~/.config/tmux, from when it was linked as a whole). Otherwise,
// links made "inside" it would end up in the dotfiles. A parent linked to anywhere else in the
// dotfiles (e.g. all of ~/.config) is an error: it isn't this Dot's to remove.
func (p *planner) clearAncestors(dst string) error {
	for dir := filepath.Dir(dst); dir != filepath.Dir(dir) && dir != p.env.Home; dir = filepath.Dir(dir) {
		if _, planned := p.links[dir]; planned || p.removed[dir] {
			return nil
		}
		if target, err := os.Readlink(dir); err == nil && p.ours(dir, target) {
			if !ours(dir, target, p.plan.Dot.Root) {
				return fmt.Errorf("%s would end up inside the dotfiles: %s is a symlink to %s", dst, dir, target)
			}
			p.removed[dir] = true
			p.add(Step{Kind: Unlink, Status: Replace, Dst: dir})
			return nil
		}
	}
	return nil
}

func (p *planner) backup(dst string) {
	p.removed[dst] = true
	p.add(Step{Kind: Backup, Status: Create, Src: dst + p.env.BackupSuffix, Dst: dst})
}

const whyParent = "one of its parent directories is a file"

// physical returns where dst will be once the links planned so far are made: a dst inside an
// already planned link is inside that link's source. The second result is false if dst is inside
// something that's planned to be removed, so nothing will be there.
func (p *planner) physical(dst string) (string, bool) {
	for dir := filepath.Dir(dst); dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
		if src, ok := p.links[dir]; ok {
			rel, _ := filepath.Rel(dir, dst)
			return filepath.Join(src, rel), true
		}
		if p.removed[dir] {
			return dst, false
		}
	}
	return dst, true
}

func (p *planner) status(src, dst string) (Status, string) {
	at, ok := p.physical(dst)
	if !ok {
		return Create, ""
	}
	return linkStatus(src, at, p.env.DotfilesDir)
}

// linkStatus compares what's at dst to a symlink to src.
func linkStatus(src, dst, dotfiles string) (Status, string) {
	info, err := os.Lstat(dst)
	if errors.Is(err, fs.ErrNotExist) {
		return Create, ""
	}
	if err != nil {
		if parentIsFile(dst) {
			return Conflict, whyParent
		}
		return Conflict, err.Error()
	}
	if target, err := os.Readlink(dst); err == nil {
		if sameFile(dst, src) || filepath.Clean(absTarget(dst, target)) == src {
			return Done, ""
		}
		if ours(dst, target, dotfiles) {
			return Replace, ""
		}
		return Conflict, "a symlink to " + target
	}
	if info.Mode().IsRegular() && sameFile(dst, src) { // a hard link (Windows)
		return Done, ""
	}
	if info.IsDir() {
		return Conflict, "a real directory"
	}
	return Conflict, "a real file"
}

func parentIsFile(path string) bool {
	for dir := filepath.Dir(path); dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
		if info, err := os.Stat(dir); err == nil {
			return !info.IsDir()
		}
	}
	return false
}

func sameFile(a, b string) bool {
	ai, aerr := os.Stat(a)
	bi, berr := os.Stat(b)
	return aerr == nil && berr == nil && os.SameFile(ai, bi)
}

func absTarget(link, target string) string {
	if filepath.IsAbs(target) {
		return target
	}
	return filepath.Join(filepath.Dir(link), target)
}

func (p *planner) ours(link, target string) bool { return ours(link, target, p.env.DotfilesDir) }

// ours reports whether link, a symlink to target, points into the dotfiles: directly, or through
// other symlinks. It may be dangling.
func ours(link, target, dotfiles string) bool {
	if within(absTarget(link, target), dotfiles) {
		return true
	}
	real, err := filepath.EvalSymlinks(link)
	if err != nil {
		return false
	}
	realDotfiles, err := filepath.EvalSymlinks(dotfiles)
	return err == nil && within(real, realDotfiles)
}

func within(path, dir string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && rel != "." && filepath.IsLocal(rel)
}

func (p *planner) dependency(dep dot.Dependency) {
	s := Step{Kind: Clone, Src: dep.Git, Dst: p.expand(dep.Dst)}
	at, ok := p.physical(s.Dst)
	info, err := os.Stat(at)
	switch {
	case !ok:
		s.Status = Create
	case err == nil && info.IsDir():
		items, err := os.ReadDir(at)
		if err == nil && len(items) == 0 {
			s.Status = Create // git clones into empty directories
		}
	case err == nil:
		s.Status, s.Why = Conflict, "a real file"
	default:
		if _, err := os.Lstat(at); err == nil {
			s.Status, s.Why = Conflict, "a broken symlink"
		} else if parentIsFile(at) {
			s.Status, s.Why = Conflict, whyParent
		} else {
			s.Status = Create
		}
	}
	if _, planned := p.links[s.Dst]; planned {
		s.Status, s.Why = Conflict, "a config entry's destination"
	}
	p.add(s)
}

func (p *planner) script(rel string) error {
	path := filepath.Join(p.plan.Dot.Root, filepath.FromSlash(rel))
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("setup script missing: %s", path)
	}
	if !hasCode(string(data)) {
		p.plan.Notes = append(p.plan.Notes, fmt.Sprintf("%s is empty; not running it", rel))
		return nil
	}
	p.add(Step{Kind: RunScript, Status: Create, Src: path})
	return nil
}

// hasCode reports whether a script has anything besides blank lines and # comments.
func hasCode(script string) bool {
	for _, line := range strings.Split(script, "\n") {
		if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "#") {
			return true
		}
	}
	return false
}
