// Package theme applies a theme to a Dot, as described by the "theme" section of its dot.json.
//
// Every application changes themes its own way, so polka doesn't assume one. A Dot can run its
// own script (scripts/theme.sh by default), which gets the theme, the application's name for it
// and the host in its environment (see Script), and does whatever that application needs.
//
// For the common cases, a Dot can instead name a built-in strategy. A theme has up to three
// layers per Dot, applied in order: base (the theme itself), common
// (tweaks shared by every host), and host (tweaks for one host). How the layers reach the
// application depends on the Dot's strategy:
//
//   - link: each layer is symlinked into the target directory as <layer><ext>
//     (e.g. base.conf); the application's config includes all of them. A layer without a file
//     is linked to an empty file, so includes never break.
//   - concat: the layers that exist are written, in order, to one target file.
//   - copy: the last layer that exists is copied to the target file.
//   - repoint: the target, a symlink the application's config already reads, is pointed at the
//     last layer that exists.
//
// Afterwards, the Dot's reload command (if any) is run so a running application picks up the
// change.
package theme

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/rewgs/polka/internal/dot"
	"github.com/rewgs/polka/internal/state"
)

// ErrUnsupported is returned by NewPlan when a Dot has no files for the requested theme.
var ErrUnsupported = errors.New("theme not supported")

// Context is what a Plan needs to know beyond the Dot itself.
type Context struct {
	// Theme is the theme to apply.
	Theme string
	// Host expands {host}. Empty means the host layer is skipped.
	Host string
	// EmptyFile is linked to in place of layers that have no file (link strategy only).
	EmptyFile string
	// Home expands a leading "~/" in the target.
	Home string
	// StateDir is polka's state directory, passed to theme scripts.
	StateDir string
	// NoReload tells theme scripts not to make running applications pick up the change.
	NoReload bool
}

// Action is one step of a Plan.
type Action interface {
	// Describe says what the action does, for dry runs and logs.
	Describe() string
	Do() error
}

// Plan is everything needed to apply a theme to one Dot.
type Plan struct {
	Dot     string
	Actions []Action
	// Reload is nil if the Dot has no reload command.
	Reload *Reload
}

// Layer is one theme layer, resolved to a path.
type Layer struct {
	Name string
	Path string
	// Exists is false if the layer has no file (only allowed for common and host).
	Exists bool
}

// NewPlan works out how to apply ctx.Theme to d. It reads the filesystem (to see which layers
// exist) but doesn't change it.
func NewPlan(d dot.Loaded, ctx Context) (*Plan, error) {
	t := d.Config.Theme
	if t == nil {
		return nil, fmt.Errorf("%s: %w: dot isn't themable", d.Config.Name, ErrUnsupported)
	}
	if !Has(d, ctx.Theme) {
		if t.UsesScript() {
			return nil, fmt.Errorf("%s: %w: no %q in theme.themes", d.Config.Name, ErrUnsupported, ctx.Theme)
		}
		return nil, fmt.Errorf("%s: %w: no %q theme (no %s)", d.Config.Name, ErrUnsupported,
			ctx.Theme, BasePath(d, ctx.Theme))
	}

	if t.UsesScript() {
		p := &Plan{Dot: d.Config.Name, Actions: []Action{&Script{
			Path:     filepath.Join(d.Root, t.ScriptPath()),
			Rel:      t.ScriptPath(),
			Dir:      d.Root,
			Theme:    ctx.Theme,
			Value:    t.Themes[ctx.Theme],
			Host:     ctx.Host,
			StateDir: ctx.StateDir,
			NoReload: ctx.NoReload,
		}}}
		if t.Reload != "" {
			p.Reload = &Reload{Command: t.Reload, Dir: d.Root}
		}
		return p, nil
	}

	layers, err := resolveLayers(d, ctx)
	if err != nil {
		return nil, err
	}
	target := expand(t.Target, ctx)
	if strings.HasPrefix(target, "~/") {
		target = filepath.Join(ctx.Home, target[2:])
	} else if !filepath.IsAbs(target) {
		target = filepath.Join(d.Root, target)
	}

	p := &Plan{Dot: d.Config.Name}
	switch t.Strategy {
	case dot.StrategyLink:
		if ctx.EmptyFile == "" {
			return nil, errors.New("link strategy needs an empty file to link missing layers to")
		}
		for _, layer := range layers {
			src := layer.Path
			if !layer.Exists {
				src = ctx.EmptyFile
			}
			ext := filepath.Ext(patternFor(t.Layers, layer.Name))
			p.Actions = append(p.Actions, &Link{
				Link:   filepath.Join(target, layer.Name+ext),
				Target: src,
				Layer:  layer.Name,
				Empty:  !layer.Exists,
			})
		}
	case dot.StrategyConcat:
		var from []string
		for _, layer := range layers {
			if layer.Exists {
				from = append(from, layer.Path)
			}
		}
		p.Actions = append(p.Actions, &Concat{Path: target, From: from})
	case dot.StrategyCopy:
		var last string
		for _, layer := range layers {
			if layer.Exists {
				last = layer.Path
			}
		}
		p.Actions = append(p.Actions, &Concat{Path: target, From: []string{last}})
	case dot.StrategyRepoint:
		var last string
		for _, layer := range layers {
			if layer.Exists {
				last = layer.Path
			}
		}
		p.Actions = append(p.Actions, &Repoint{Link: target, Target: last})
	default:
		return nil, fmt.Errorf("%s: unknown strategy %q", d.Config.Name, t.Strategy)
	}

	if t.Reload != "" {
		p.Reload = &Reload{Command: t.Reload, Dir: d.Root}
	}
	return p, nil
}

// Execute runs the plan's actions, stopping at the first error, then its reload command
// unless noReload is set. A failed reload is returned as a *ReloadError, so callers can treat
// it as a warning: the theme files are already in place.
func (p *Plan) Execute(noReload bool) error {
	for _, a := range p.Actions {
		if err := a.Do(); err != nil {
			return fmt.Errorf("%s: %w", p.Dot, err)
		}
	}
	if p.Reload != nil && !noReload {
		if err := p.Reload.Do(); err != nil {
			return &ReloadError{Dot: p.Dot, Err: err}
		}
	}
	return nil
}

// ReloadError is returned by Execute when everything but the reload command succeeded.
type ReloadError struct {
	Dot string
	Err error
}

func (e *ReloadError) Error() string { return fmt.Sprintf("%s: reload: %v", e.Dot, e.Err) }
func (e *ReloadError) Unwrap() error { return e.Err }

func resolveLayers(d dot.Loaded, ctx Context) ([]Layer, error) {
	var layers []Layer
	for _, l := range d.Config.Theme.Layers.All() {
		if l.Name == "host" && ctx.Host == "" {
			layers = append(layers, Layer{Name: l.Name})
			continue
		}
		path := filepath.Join(d.Root, expand(l.Pattern, ctx))
		_, err := os.Stat(path)
		exists := err == nil
		if l.Name == "base" && !exists {
			return nil, fmt.Errorf("%s: base layer for %q missing: %s", d.Config.Name, ctx.Theme, path)
		}
		layers = append(layers, Layer{Name: l.Name, Path: path, Exists: exists})
	}
	return layers, nil
}

// BasePath returns the path of d's base layer file for theme.
func BasePath(d dot.Loaded, theme string) string {
	return filepath.Join(d.Root, expand(d.Config.Theme.Layers.Base, Context{Theme: theme}))
}

// Has reports whether d has theme: whether it's in theme.themes, or, for a Dot with a
// strategy, whether its base layer file for it exists.
func Has(d dot.Loaded, theme string) bool {
	if d.Config.Theme == nil {
		return false
	}
	if d.Config.Theme.UsesScript() {
		_, ok := d.Config.Theme.Themes[theme]
		return ok
	}
	info, err := os.Stat(BasePath(d, theme))
	return err == nil && !info.IsDir()
}

func patternFor(l dot.Layers, name string) string {
	for _, layer := range l.All() {
		if layer.Name == name {
			return layer.Pattern
		}
	}
	return ""
}

func expand(pattern string, ctx Context) string {
	return strings.NewReplacer("{theme}", ctx.Theme, "{host}", ctx.Host).Replace(pattern)
}

// Link points Link at Target.
type Link struct {
	Link   string
	Target string
	Layer  string
	// Empty is true when Target is the empty file standing in for a missing layer.
	Empty bool
}

func (l *Link) Describe() string {
	if l.Empty {
		return fmt.Sprintf("link %s -> (empty: no %s layer)", l.Link, l.Layer)
	}
	return fmt.Sprintf("link %s -> %s", l.Link, l.Target)
}

func (l *Link) Do() error { return state.SymlinkAtomic(l.Target, l.Link) }

// Script runs a Dot's theme script, from the Dot's root, with this in its environment:
//
//	POLKA_THEME        the theme (polka's name for it; a fallback's, if one stands in)
//	POLKA_THEME_VALUE  the application's name for it, from theme.themes
//	POLKA_HOST         the host whose config applies; empty if there's none
//	POLKA_STATE_DIR    polka's state directory, for files the application reads
//	POLKA_NO_RELOAD    "1" if running applications shouldn't be told; else empty
//
// The script's output is passed on. Dry runs don't run it.
type Script struct {
	Path, Rel, Dir string
	Theme, Value   string
	Host, StateDir string
	NoReload       bool
}

func (s *Script) Describe() string {
	return fmt.Sprintf("run %s (theme %s: %q)", s.Rel, s.Theme, s.Value)
}

func (s *Script) Do() error {
	cmd := exec.Command(s.Path)
	cmd.Dir = s.Dir
	noReload := ""
	if s.NoReload {
		noReload = "1"
	}
	cmd.Env = append(os.Environ(),
		"POLKA_THEME="+s.Theme,
		"POLKA_THEME_VALUE="+s.Value,
		"POLKA_HOST="+s.Host,
		"POLKA_STATE_DIR="+s.StateDir,
		"POLKA_NO_RELOAD="+noReload,
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		if msg := strings.TrimSpace(string(out)); msg != "" {
			return fmt.Errorf("%s: %w: %s", s.Rel, err, msg)
		}
		return fmt.Errorf("%s: %w", s.Rel, err)
	}
	return nil
}

// Repoint makes Link a symlink to Target. Link may be missing or a symlink; anything else there
// is left alone and reported, since it isn't polka's to replace.
type Repoint struct {
	Link   string
	Target string
}

func (r *Repoint) Describe() string { return fmt.Sprintf("point %s -> %s", r.Link, r.Target) }

func (r *Repoint) Do() error {
	info, err := os.Lstat(r.Link)
	switch {
	case errors.Is(err, os.ErrNotExist):
	case err != nil:
		return err
	case info.Mode()&os.ModeSymlink == 0:
		return fmt.Errorf("%s isn't a symlink; not replacing it", r.Link)
	}
	return state.SymlinkAtomic(r.Target, r.Link)
}

// Concat writes the contents of From, in order, to Path.
type Concat struct {
	Path string
	From []string
}

func (c *Concat) Describe() string {
	return fmt.Sprintf("write %s from %s", c.Path, strings.Join(c.From, " + "))
}

func (c *Concat) Do() error {
	var b strings.Builder
	for i, path := range c.From {
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if i > 0 {
			b.WriteString("\n")
		}
		b.Write(data)
		if len(data) > 0 && data[len(data)-1] != '\n' {
			b.WriteString("\n")
		}
	}
	return state.WriteFileAtomic(c.Path, []byte(b.String()))
}

// Reload runs Command with sh, from Dir.
type Reload struct {
	Command string
	Dir     string
}

func (r *Reload) Describe() string { return "run " + r.Command }

func (r *Reload) Do() error {
	cmd := exec.Command("sh", "-c", r.Command)
	cmd.Dir = r.Dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		if msg := strings.TrimSpace(string(out)); msg != "" {
			return fmt.Errorf("%w: %s", err, msg)
		}
		return err
	}
	return nil
}
