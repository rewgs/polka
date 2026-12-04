# polka

**A half-step toward a declarative environment.**

Most dotfiles managers assume one config per app. My dotfiles don't fit that: I often have separate configs for different computers (I like computers and thus have many). I kept solving the same problems over and over: how to separate config data specific to one machine from config data shared by all of them, re-using configs from other machines, etc. Changing themes for Neovim and Hyprland and Kitty and so on and so on became an increasingly time-consuming process.

Polka turns those chores into data: each app gets a small `dot.json` saying what it needs, and polka does it.

## Why "polka?"

The polka is often said to get its name from the Czech _půlka_, "half", after the dance's quick half-steps. That's a fair description of _this_ "polka," too -- it's a half-step toward what Nix/Home Manager gives you: declarative configuration via file stored in a `git` repo, with the ability to quickly and easily apply said config to any machine.

It stops well short of the rest, however. I always bounced off of Nix/Home Manager -- they're too big, heavy, opinionated. It seemed crazy to me that I'd have to learn a whole new programming language when, to my grug brain, Lua or even JSON (as I chose here) should do.

So, there's no store, no hashing, no new language -- but also no rebuilding your system. Your apps keep their own config files, in their own formats, and your package manager keeps its job. What you give up is Nix's guarantee of exact reproducibility.

| The chore                                   | What the scripts did                                                 | What polka does                                          |
| ------------------------------------------- | -------------------------------------------------------------------- | -------------------------------------------------------- |
| Put configs in place                        | Symlinked them by hand, often running `rm -rf` on whatever was there | Links what `config` lists, and never deletes a real file |
| Several links for one app                   | A block of code for each                                             | A list in `config`                                       |
| Link a folder's contents into a real folder | A loop                                                               | `"contents": true`                                       |
| Different destinations per OS               | `if` statements, or a second script                                  | One entry per OS                                         |
| A config per machine                        | A host picker copied from script to script                           | `"host": true`, and one picker for every app             |
| A machine with no config of its own         | Asked every time                                                     | Uses a fallback, or asks once and remembers              |
| Fetch what a config depends on              | `git clone`, with its own checks                                     | `dependencies`                                           |
| Switch themes                               | Edited by hand, app by app                                           | `polka theme set`                                        |
| Preview changes                             | Only if the script had a dry run                                     | `-n`, for everything polka does itself                   |
| Anything unusual                            | A script                                                             | Still a script, run last                                 |

That last row is important. `dot.json` is plain, strictly checked JSON, with no conditionals, no templating, and no custom questions. If something doesn't fit, it belongs in a script.

```sh
$ polka theme set gruvbox-material
btop: applied
fuzzel: applied
ghostty: applied
hyprland: applied
kitty: applied
neovim: applied
tmux (gruvbox, standing in for gruvbox-material): applied
waybar: applied
wayle: applied
weechat: applied
wezterm: applied
```

Every app switches, and each running one reloads live: kitty, nvim, tmux, Hyprland and the rest. tmux has no gruvbox-material theme, so it falls back to plain gruvbox.

## Your dotfiles don't depend on polka

**Remove polka, and everything should still work. You only lose its conveniences.** That's a rule for polka's own design, and a recommendation for how to use it:

- `dot.json` only describes your dotfiles; your apps never read it. Plain symlinks, or your own scripts, can do the same job.
- Configs keep their normal theme setup: the theme plugin, built-in theme or theme file the app usually uses, with a default from your dotfiles. Polka's choice is layered after it, if it's there. An app that can't skip a missing file needs a default put in place by whatever sets it up.

## Contents

- [Your dotfiles don't depend on polka](#your-dotfiles-dont-depend-on-polka)
- [Status](#status)
- [Install](#install)
- [Dotfiles layout](#dotfiles-layout)
- [`polka setup`](#polka-setup)
- [`polka theme`](#polka-theme)
- [`dot.json` reference](#dotjson-reference)
- [Polka's config](#polkas-config)
- [Per-machine state](#per-machine-state)
- [Roadmap](#roadmap)
- [Development](#development)

## Status

| Feature                                                                                   | State                                                                               |
| ----------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------- |
| `polka theme` (switch every app's theme, layered overrides, theme fallbacks, live reload) | **Works.** Used daily on Linux.                                                     |
| Loading and validating `dot.json` / polka's config                                        | **Works.**                                                                          |
| Per-host config lookup ("this machine has no config; use or copy another host's?")        | **Works.**                                                                          |
| `polka setup` / `polka dot setup` (link configs, fetch dependencies, run setup scripts)   | **Works** on Linux.                                                                 |
| Presets in polka's config (named groups of dots per platform)                             | **Works.**                                                                          |
| `polka dot new` (scaffold a new app directory)                                            | **Not implemented.**                                                                |
| macOS                                                                                     | **Untested.** Nothing is Linux-only by design, but it hasn't been run on a Mac yet. |
| Windows                                                                                   | **Untested.** Reload commands run through `sh`.                                     |

## Install

Requires Go 1.27+.

```sh
git clone git@github.com:rewgs/polka.git
cd polka
make install                # builds bin/polka, installs it to ~/.local/bin
make install PREFIX=/usr/local   # or somewhere else
```

On Linux, `make install` also adds an app launcher entry, so you can switch themes from fuzzel, rofi, or any launcher that reads `.desktop` files. Type `theme`, press enter, and pick from a menu of themes (the current one is marked), or `toggle`. Variables:

| Variable        | Default                                                           |                                                                                                       |
| --------------- | ----------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------- |
| `LAUNCHER_WORD` | `theme`                                                           | The entry's name: what you type in the launcher.                                                      |
| `LAUNCHER_MENU` | `fuzzel --dmenu --prompt '<word>: '`                              | The menu command. Any dmenu-style command works: `rofi -dmenu`, `wofi --dmenu`, `tofi`, `bemenu`, ... |
| `APPS_DIR`      | `$XDG_DATA_HOME/applications`, else `~/.local/share/applications` | Where the entry goes.                                                                                 |
| `DESKTOP`       | `1`                                                               | `DESKTOP=0` skips it.                                                                                 |

`make uninstall` removes the binary and the entry. Without a checkout: `go install github.com/rewgs/polka/cmd/polka@latest` (or `@<commit>`), then `polka theme desktop` for the launcher entry.

`polka version` prints the commit polka was built from (`--commit` for just the hash).

Polka reads its own config from `~/.config/polka.json` (see [Polka's config](#polkas-config)); `polka theme` needs at least the list of themes there. It finds your dotfiles from, in order: `--dotfiles <dir>`, `$DOTFILES`, the config's `dotfiles`, `~/dotfiles`, or the current directory if it's named `dotfiles`.

## Dotfiles layout

```
dotfiles
├── polka
│   └── config
│       └── polka.json      <- polka's own config (themes, ...), linked to ~/.config/polka.json
├── kitty
│   ├── dot.json            <- describes kitty to polka
│   ├── scripts
│   │   └── setup.sh
│   └── config
│       ├── common          <- shared by every host
│       │   └── themes
│       │       ├── onedark.conf
│       │       ├── gruvbox-material.conf
│       │       └── overrides
│       │           └── onedark.conf       <- tweaks to onedark, on every host
│       ├── rewgs-x1c11     <- one directory per host (matched against the hostname)
│       │   ├── kitty.conf
│       │   └── themes
│       │       └── overrides
│       │           └── onedark.conf       <- tweaks to onedark, on this host only
│       └── rewgs-arch
│           └── kitty.conf
└── ...
```

**A directory with a `dot.json` is a dot**, at any depth, so how you arrange them is up to you: `shells/zsh` and `shells/bash` can sit next to a `shells/common` that isn't a dot. Polka doesn't look for dots inside other dots, hidden directories, other git repositories (submodules, vendored plugins), or symlinks.

A dot goes by its name, its path (`shells/zsh`), or its directory's name if only one dot has that. Names have to be unique; dots that share one are reported and left out.

Everything in a dot's `config` directory configures the app.

## `polka setup`

```
polka setup                     set up the dots in the "default" preset; without one, list what there is
polka setup <dot...>            set up these dots
polka setup --preset <name>     set up a preset's dots
polka setup --all               set up every dot
polka dot setup <dot...>        set up these dots, without asking first

  -n, --dry-run    show what would be done, do nothing
  --no-confirm     don't ask first (polka setup only; polka dot setup never does)
  --backup         rename whatever is in the way of a link, instead of stopping
```

Setting up a dot links its config into place, clones its dependencies, and then runs its setup script, if it has one. Polka shows the whole plan and asks before doing any of it. Presets and `--all` skip apps that aren't installed. One dot's failure doesn't stop the others.

**Real files are never replaced or deleted.** Only symlinks that point into your dotfiles are. If anything else is where a link should go, that dot isn't set up at all; `--backup` renames what's there instead. (Setup scripts can do anything, of course.)

How a dot is set up is described by `setup` in its `dot.json`. Either it's a script, and that's all there is to it:

```json
{ "setup": "scripts/setup.sh" }
```

or it says what's needed, in up to three parts: `config`, `dependencies`, and `script`. Scripts are one way to say it, not the only way; polka isn't a script runner.

### `config`: where things go

The simple case is a destination. The source is this host's directory if the dot has `hosts`, and `config/` otherwise:

```json
{ "hosts": "config", "setup": { "config": "~/.config/kitty" } }
```

Otherwise it's a list:

```json
{
    "hosts": "config",
    "setup": {
        "config": [
            { "host": true, "src": "btop.conf", "dst": "~/.config/btop/btop.conf" },
            { "src": "themes", "dst": "~/.config/btop/themes" }
        ]
    }
}
```

| Field      | Description                                                                                                   |
| ---------- | ------------------------------------------------------------------------------------------------------------- |
| `dst`      | Required. The exact path of the link. Absolute, or starting with `~/`.                                        |
| `src`      | A path inside the source folder. Leave it out for the whole folder.                                           |
| `host`     | `true`: the source folder is this host's directory, instead of `config/`.                                     |
| `contents` | `true`: link each (non-hidden) item inside the source into the directory `dst`, instead of the source itself. |

Either form can be given per OS: `{ "linux": ..., "darwin": ..., "windows": ... }`. On Windows, where symlinks need privileges, polka falls back to junctions and hard links (untested).

### Which host's config?

1. This machine's own directory.
2. A **saved choice**: an earlier answer to 4, in `~/.local/state/polka/hosts.json`.
3. The **fallback** set for this machine in polka's config: `"hosts": { "new-laptop": { "fallback": "old-laptop" } }`.
4. **Ask**, if there's a terminal: use another host's config as-is, or copy it for this host. Nothing is copied until you confirm the plan.

### Dependencies

```json
{
    "setup": {
        "dependencies": [{ "git": "https://github.com/tmux-plugins/tpm", "dst": "~/.tmux/plugins/tpm" }]
    }
}
```

What the config needs that isn't in your dotfiles. They're cloned once; if `dst` exists, it's left alone. (Installing the app itself isn't setup's job.)

### Setup scripts

`setup.script` is for whatever the rest can't express. It runs last, from the dot's directory, with `POLKA_DOTFILES`, and, if the dot has `hosts`, `POLKA_HOST` and `POLKA_HOST_DIR`. A dry run doesn't run it.

## `polka theme`

```
polka theme                          print the current theme
polka theme list                     list themes and the apps that have each (* marks the current one)
polka theme set <theme>              apply a theme to every app
polka theme toggle                   apply the next theme in list order
polka theme apply                    re-apply the current theme
polka theme menu                     pick a theme from a menu (fuzzel, rofi, ...) and apply it
polka theme desktop                  write an app launcher entry that opens the menu (see below)

Options for set, toggle, and apply:
  -n, --dry-run     show what would change, change nothing
  --no-reload       update theme files without telling running apps
  --only a,b        only these apps (by name or directory); doesn't change the recorded current theme

Options for every polka command:
  --config <file>   polka's config (default: ~/.config/polka.json)
  --dotfiles <dir>  the dotfiles directory
  --host <name>     act as another host, e.g. `polka theme set onedark -n --host rewgs-arch`
```

### The idea: every app changes themes its own way

Polka never generates an app's config, and it doesn't use a universal color format. There's also no one way to change an app's theme: tmux gets themes from TPM plugins, Ghostty and WezTerm pick a built-in theme by name, VS Code stores the theme in its settings, Hyprland just reads some colors. Forcing all of them into one scheme would make every config strange. So polka only does the parts that are the same for every app (which themes there are, fallbacks, the current theme, which host's config applies, the menu), and each app applies a theme **the way that app normally does**.

An app does that in one of two ways:

- **Its own script** (see [Theme scripts](#theme-scripts)): `scripts/theme.sh` gets the theme and does whatever the app needs. This is the general case.
- **A built-in strategy**, for apps that load a theme file in their own format through their own include, import or theme mechanism. Polka points that file at the right theme, then runs the app's normal reload command (a signal, `hyprctl reload`, ...). The only thing in the app's config that's about polka is where the theme files are (see [Your dotfiles don't depend on polka](#your-dotfiles-dont-depend-on-polka)).

Either way, the theme itself is whatever the app normally uses: a TPM plugin, a built-in theme's name, a theme file. Polka doesn't copy themes into your dotfiles.

### Theme scripts

Without a `strategy`, an app's `theme` section lists the themes it has, each mapped to the app's own name for it:

```json
"theme": {
    "themes": {
        "onedark": "Atom One Dark",
        "gruvbox-material": "Gruvbox Material"
    }
}
```

Polka runs `scripts/theme.sh` (or `theme.script`) from the app's directory, with:

| Variable            | Value                                                                                       |
| ------------------- | ------------------------------------------------------------------------------------------- |
| `POLKA_THEME`       | The theme: polka's name for it (a fallback's, if one stands in).                            |
| `POLKA_THEME_VALUE` | The app's name for it, from `themes`.                                                       |
| `POLKA_HOST`        | The host whose config applies (see [Which host's overrides?](#which-hosts-overrides)). Empty if there's none. |
| `POLKA_STATE_DIR`   | Polka's state directory (`~/.local/state/polka`), for files the app reads.                  |
| `POLKA_NO_RELOAD`   | `1` with `--no-reload`: don't tell running instances. Otherwise empty.                      |

The script must be executable. A non-zero exit fails that app, with the script's output as the error. Dry runs don't run scripts; they only say which would run.

A script shouldn't change files tracked in your dotfiles: every switch would show up in `git status`. Write the choice somewhere the app reads, like polka's state directory or the app's own (untracked) settings.

### Layers

Each app has up to three layers per theme, applied in order. Later layers win.

| Layer    | Purpose                                   |
| -------- | ----------------------------------------- |
| `base`   | The theme itself. Required.               |
| `common` | Your tweaks to that theme, on every host. |
| `host`   | Your tweaks to that theme, on one host.   |

An override contains only what it changes, so you can retheme one color in one part of one app on one machine: one line in one file.

### Strategies: built-in ways for the layers to reach the app

Different apps can combine files in different ways, so each app's `dot.json` picks a strategy:

| Strategy | What polka does                                                                                                                                                                              | For apps that...                                        | Examples                                                               |
| -------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------- | ---------------------------------------------------------------------- |
| `link`   | Symlinks each layer into the target directory as `<layer><ext>` (`base.conf`, `common.conf`, `host.conf`). A layer with no file links to an empty file. The app's config includes all three. | can include files, with later values winning            | kitty, ghostty, wezterm, neovim, Hyprland, fuzzel, wayle, waybar       |
| `concat` | Writes the layers that exist, in order, into one target file.                                                                                                                                | can't include files, but let later keys win             | btop, WeeChat                                                          |
| `copy`   | Copies the last layer that exists to the target file.                                                                                                                                        | can do neither (e.g. TOML, which forbids repeated keys) | (planned: Halloy)                                                      |
| `repoint` | Points the target, a symlink the app's config already reads (usually one setup made), at the last layer that exists. Never replaces anything but a symlink.                                | choose a theme with a whole config file, e.g. a theme plugin declaration | tmux (each theme file declares its TPM plugin)                         |

Links and files are always replaced atomically (written under a temporary name, then renamed), and never by writing through an existing symlink.

### Which host's overrides?

`{host}` in a layer path is the host whose overrides apply. Polka picks it like this:

1. **Apps without per-host configs** (no `hosts` in `dot.json`): this machine's hostname.
2. This machine's own host directory, if it has one.
3. A saved choice, or the configured fallback (see [Which host's config?](#which-hosts-config)).
4. Otherwise, skip the host layer and say so. Switching themes never asks; only setup does.

### Theme fallbacks

Not every app has every theme. A theme in [polka's config](#polkas-config) can name a fallback:

```json
{ "name": "gruvbox-material", "fallback": "gruvbox" }
```

Now an app without `gruvbox-material` gets `gruvbox`. Chains work (`a -> b -> c`); loops are rejected. The recorded current theme stays the one you asked for, and `polka theme list` shows fallbacks (`tmux via gruvbox`). A fallback doesn't need to be listed as a theme itself; if it isn't, it's never offered on its own (by `set`, `toggle`, or the menu).

### What gets skipped

- Apps that aren't installed (their `exe`, or `name`, isn't on `PATH`).
- Apps without the requested theme or any fallback for it.
- A `dot.json` that fails to load is reported as a warning. It doesn't block the other apps.

A failed reload is reported as a warning, not an error: the theme files are already in place, and the app will pick them up next time it starts.

### The menu, and the launcher entry

`polka theme menu` lists the themes from polka's config, in order, with the current one marked, plus `toggle`, in a dmenu-style menu, and applies what you pick. A dmenu-style menu reads items on stdin and prints the choice. The default is `fuzzel --dmenu`; `--menu '<command>'` picks another (`rofi -dmenu`, `wofi --dmenu`, ...). Dismissing the menu does nothing. Since this usually runs with no terminal, errors are shown with `notify-send` when it's installed.

`polka theme desktop` writes one `.desktop` file (`polka-theme.desktop`) that runs the menu. Its name is the word you type in your launcher. Options: `--word` (default `theme`), `--menu`, `--dir`, `--remove`, and `-n` to print the entry instead. The entry runs polka by absolute path, with `--dotfiles` filled in, because launchers often don't have your shell's `PATH` or `$DOTFILES`. Themes are read when the menu opens, so adding a theme needs no re-run. It only touches files it wrote (marked `X-Polka-Generated=true`). `make install` runs it for you.

(Why a menu and not one entry per theme, or desktop actions? A `.desktop` file can't take typed arguments, and fuzzel only lists desktop actions with `show-actions=yes`, which applies to every app.)

### Example: kitty

`kitty/dot.json`:

```json
{
    "name": "kitty",
    "hosts": "config",
    "setup": { "config": "~/.config/kitty" },
    "theme": {
        "strategy": "link",
        "layers": {
            "base": "config/common/themes/{theme}.conf",
            "common": "config/common/themes/overrides/{theme}.conf",
            "host": "config/{host}/themes/overrides/{theme}.conf"
        },
        "target": "~/.local/state/polka/theme/kitty",
        "reload": "pkill -USR1 -x kitty; true"
    }
}
```

`kitty/config/rewgs-x1c11/kitty.conf`:

```conf
include ../common/themes/onedark.conf
include ~/.local/state/polka/theme/kitty/base.conf
include ~/.local/state/polka/theme/kitty/common.conf
include ~/.local/state/polka/theme/kitty/host.conf
```

Reload commands should be no-ops when the app isn't running (hence `; true`). Otherwise every switch reports a failed reload.

## `dot.json` reference

All paths are relative to the app's directory unless noted otherwise.

| Field                 | Type                               | Description                                                                                                                                                                                                              |
| --------------------- | ---------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `name`                | string                             | The app's name. Defaults to the directory name.                                                                                                                                                                          |
| `exe`                 | string                             | The executable, if it isn't `name` (e.g. `nvim` for `neovim`). Used to tell whether the app is installed.                                                                                                                |
| `hosts`               | string                             | The directory holding one subdirectory per host: `"config"`, or one inside it. Omit if the app has no per-host configs. Subdirectories named `common` or `themes`, hidden ones, and ones starting with `_` aren't hosts. |
| `setup`               | string, or object                  | How the dot is set up: a script, or the parts below.                                                                                                                                                                     |
| `setup.config`        | string, list, or object            | Where the config goes (see [`config`](#config-where-things-go)).                                                                                                                                                         |
| `setup.dependencies`  | list                               | Git repositories the config needs (see [Dependencies](#dependencies)).                                                                                                                                                   |
| `setup.script`        | string, or object                  | A script to run last: one for every OS (`"scripts/setup.sh"`), or one per OS (`{"linux": "scripts/setup.sh", "windows": "scripts/setup.ps1"}`).                                                                          |
| `theme.strategy`      | `"link"` \| `"concat"` \| `"copy"` \| `"repoint"` | A built-in way for the layers to reach the app (see [Strategies](#strategies-built-in-ways-for-the-layers-to-reach-the-app)). Leave out to use a [theme script](#theme-scripts). |
| `theme.themes`        | object                             | Without a strategy, required: each theme the app has, mapped to the app's name for it (`{"onedark": "Atom One Dark"}`). |
| `theme.script`        | string                             | Without a strategy: the script that applies a theme. Default: `scripts/theme.sh`. |
| `theme.layers.base`   | string                             | With a strategy: the theme file. Required. Must contain `{theme}`, and not `{host}`. The app has a theme exactly when this file exists for it.                                                                                            |
| `theme.layers.common` | string                             | Optional. Must contain `{theme}`.                                                                                                                                                                                        |
| `theme.layers.host`   | string                             | Optional. Must contain `{theme}`; usually contains `{host}`.                                                                                                                                                             |
| `theme.target`        | string                             | `link`: the directory for the pointers. `concat`/`copy`: the file to write. `repoint`: the symlink to point at the theme. May be absolute, start with `~/`, or be relative to the app's directory, and may contain `{host}`.                                           |
| `theme.reload`        | string                             | Optional. A shell command (run with `sh`, from the app's directory) that makes running instances pick up the change.                                                                                                     |

Polka rejects keys it doesn't know. For completion and checking in your editor, point at the [JSON Schema](./schema/dot.schema.json):

```json
{
    "$schema": "https://raw.githubusercontent.com/rewgs/polka/main/schema/dot.schema.json"
}
```

(`polka.json` has [one too](./schema/polka.schema.json).)

## Polka's config

`~/.config/polka.json` (or `$XDG_CONFIG_HOME/polka.json`; `--config` to use another). Keep it in your dotfiles and symlink it into place. Polka isn't a dot itself, so it has no `dot.json`.

```json
{
    "dotfiles": "~/dotfiles",
    "install": { "method": "go-install" },
    "themes": [
        { "name": "onedark" },
        { "name": "gruvbox-material", "fallback": "gruvbox" }
    ]
}
```

| Field               | Description                                                                                                                                                                        |
| ------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `themes`            | The themes `polka theme` offers, in order: the order `toggle` and the menu use. Each theme is listed once; an app has it if the app's base theme file exists.                      |
| `themes[].name`     | The theme's name, as used in `{theme}` in each app's `dot.json`.                                                                                                                   |
| `themes[].fallback` | Optional. The theme to use for apps that don't have this one (see [Theme fallbacks](#theme-fallbacks)). Apps with neither are left alone.                                          |
| `dotfiles`          | Optional. The dotfiles directory (`~/` allowed). Checked after `--dotfiles` and `$DOTFILES`, which matters when polka runs from an app launcher, without your shell's environment. |
| `install.method`    | How to install polka. Read by the dotfiles' install script (polka may not be installed yet), not by polka itself.                                                                  |
| `presets`           | Named groups of dots for `polka setup`: `[{ "name": "default", "platforms": ["linux"], "dots": ["kitty", "zsh"] }]`. Leave out `platforms` for all of them.                        |
| `hosts`             | Settings for machines, by hostname. `fallback` names the host whose config to use for dots where this one has none.                                                                |

## Per-machine state

Everything polka records about a machine lives in `~/.local/state/polka/`:

| Path            | Contents                                                                                                             |
| --------------- | -------------------------------------------------------------------------------------------------------------------- |
| `theme/current` | The current theme's name.                                                                                            |
| `theme/<app>/`  | `link`-strategy pointers.                                                                                            |
| `theme/empty`   | The empty file that missing layers link to. It's a real file because some apps (ghostty) refuse to read `/dev/null`. |
| `hosts.json`    | Saved "use this other host's config" choices, per app.                                                               |

`$XDG_STATE_HOME` is deliberately ignored. App configs reference these paths literally, because some apps (fuzzel's `include`, wayle's `imports`) can't expand environment variables. Polka and those configs have to agree on one fixed location.

## Roadmap

- **Themes for Obsidian, VS Code and the JetBrains IDEs,** as [theme scripts](#theme-scripts), in that order.
- **Theme files written inside the dotfiles:** btop's `concat` target (`btop/config/themes/current.theme`) and fuzzel's `link` target (`fuzzel/config/<host>/current-theme/`) are in the dotfiles repo, so a theme switch can show up in `git status`. Move them out (e.g. to polka's state directory), or make sure they're ignored.
- **Presets.** They work (`polka setup --preset <name>`), but none are defined yet. Decide which ones to have and what goes in each, starting with `default`; without it, plain `polka setup` only lists what there is.
- **Theme section without placeholders:** replace the `{theme}`/`{host}` paths in `dot.json`'s `theme` with fields, like `config`'s.
- **`install` and `reload` keys in `dot.json`,** with the same shape as `setup`: a script, or a description of what to do.
- **`polka eject`:** write plain setup scripts from `dot.json`, for using the dotfiles without polka.
- **`polka status` and `polka unlink`:** show and undo what setup did.
- **`polka dot new`:** scaffold a new app directory (`config/`, `README.md`, a starter `dot.json`), optionally with a directory for this host and theme files.
- **`polka dot <command>`:** commands that act on one app (one dot), e.g.:
    - `install`: install the app itself, e.g. through a package manager.
    - `reload`: make the running app reload its config (`theme.reload` today).
    - Alongside the existing (unimplemented) `new`.
    - **Scripts live in a `scripts/` directory in each dot**, named after the command they implement:
        ```
        kitty/
        ├── dot.json
        ├── config/
        └── scripts/
            ├── setup.sh        <- `polka dot kitty setup`
            ├── reload.sh       <- `polka dot kitty reload`
            └── install/        <- a command can be a directory of scripts, e.g. one per
                ├── pacman.sh      package manager or OS, chosen by a preference or flag
                └── brew.sh        (like the dotfiles' polka/scripts/install/methods/)
        ```
        The command name maps to the file or directory, so `dot.json` would only need entries to override the convention, e.g. per OS or for an unusual name. The dotfiles already keep their scripts this way; what's left is the commands.
    - Still to decide:
        - **Argument order:** `polka dot setup kitty` vs. `polka dot kitty setup`.
        - **Picking within a directory:** how `polka dot <app> install` chooses one script from `scripts/install/` (OS, available package manager, a preference in polka's config, `--method`).
        - **Unknown commands:** whether any script in `scripts/` becomes a command (`polka dot <app> <anything>`, like `package.json` scripts), or only known ones.
- **Copied (not linked) configs, for apps that rewrite their own files** (designed, on hold; nothing is built). WeeChat saves its settings into its config files, so when they're symlinked, every theme switch changes tracked files. For such apps, polka would **copy** files into place instead, and move changes between the two sides on request (the chezmoi model).
    - **Proposed: `copy` on a `setup.config` entry.** (It replaces an earlier idea, a separate `sync` section.)
        ```json
        "setup": {
            "config": [
                { "src": "themes", "dst": "~/.config/weechat/themes" },
                {
                    "src": "*.conf",
                    "dst": "~/.config/weechat",
                    "copy": { "save": "scripts/save.sh", "filter": "scripts/filter.py", "reload": "scripts/reload.sh" }
                }
            ]
        }
        ```
    - **Setup** copies files that are missing, and never overwrites one that's there.
    - **`polka dot capture <dot>`** copies live changes into the dotfiles, to review and commit. **`polka dot apply <dot>`** copies the dotfiles' version to the live one (e.g. after a `git pull`).
    - **Last shared version:** polka keeps a copy in its state folder, so it knows which side changed. If both did, it refuses and shows the diff.
    - **Scripts** are for what only the app knows: `save` (before capture: make the app write its settings), `filter` (on capture: keep what doesn't belong in git, like the active theme's colors, out of the files), and `reload` (after apply).
    - **Without polka,** the dot's own setup script makes the same links and copies. Only capture and apply are lost; `cp` does their job.
    - **Secrets never sync:** only files matching `src` in the dotfiles are considered, and WeeChat's `sec.conf` isn't tracked.
    - **The cost:** changes made inside the app no longer show up in `git status`; you have to capture them. `polka status` could report them.
    - **Alternative considered:** a git clean filter that swaps the default theme's values in when staging. Nothing new in polka, and the app's changes still show in git, but every clone needs it configured, it only helps this case, and secrets and logs stay in the repo's folder.
    - **To decide:**
        1. Is `copy` on a config entry right, rather than a `sync` section?
        2. Is refusing enough when both sides changed, at least at first? (The alternative is a three-way merge.)
        3. WeeChat only, at first? btop was grouped with it, but its tracked file hasn't shown changes from theme switches.
        4. Are `capture` and `apply` the right names? (`pull` and `push` sound like git.)
- **macOS:** run and test on macOS, including Mac-only theme targets (iTerm2 dynamic profiles, Halloy).
- **Run `polka theme apply` during setup**, so a fresh machine gets its theme pointers without a separate step.
- Add shell auto-complete.
- Define a remote repository/database of themes. Run `polka update` to refresh the local cache.

### Undecided: launcher settings

Today the launcher entry's word (`theme`) and menu command (`fuzzel --dmenu ...`) are set when the `.desktop` file is written: `polka theme desktop --word/--menu`, which `make install` fills from `LAUNCHER_WORD`/`LAUNCHER_MENU`. Ideas considered, none chosen yet:

- **Set them in polka's config**, e.g. `"launcher": {"word": "theme", "menu": "fuzzel --dmenu ..."}`. `polka theme desktop` would use these values, with `--word`/`--menu` and the Makefile variables still able to override them.
- **Read the menu command when the menu opens**, instead of writing it into the `.desktop` file:
    - The entry's run line would become just `polka theme --config <absolute path> menu`. `polka theme menu` would take `--menu`, else the config's value, else the fuzzel default.
    - The prompt would be built from the word at the same time.
    - The config path is written in as an absolute path because launchers don't get your shell's environment (e.g. `$XDG_CONFIG_HOME`). The config's `"dotfiles"` would then make `--dotfiles` unnecessary.
- **The word itself can't be read when the menu opens.** It's the entry's `Name=`, which the launcher reads from the file, so changing it always means rewriting the file. Options:
    - The dotfiles' `polka/scripts/setup.sh` runs `polka theme desktop` after linking the config.
    - Any `polka theme` command checks the entry's name against the config and rewrites it if they differ. This helps less than it sounds: you'd look for the new word in the launcher before running polka again.
- **Unclear:** whether launcher settings belong in polka's config at all, versus staying install-time options. The trade-off is one place to configure versus one more thing in the config.

## Development

```sh
make            # build bin/polka
make test       # go test ./...
make check      # gofmt check, go vet, and tests
make help       # every target
```

| Package            | What's in it                                                                                                    |
| ------------------ | --------------------------------------------------------------------------------------------------------------- |
| `cmd/polka`        | The CLI (`urfave/cli/v3`). `theme.go` is the `polka theme` command, `version.go` `polka version`.               |
| `internal/dot`     | `dot.json` loading/validation (`config.go`, `setup.go`), and finding dots (`discover.go`).                      |
| `internal/hostdir` | Per-host config lookup (`choose.go`), and the use-or-copy prompt (`prompt.go`).                                 |
| `internal/setup`   | Plans how to set up a dot (`plan.go`), and does it (`execute.go`).                                              |
| `internal/theme`   | Turns a dot plus a theme into a plan of actions (`theme.go`), and runs a switch across every dot (`switch.go`). |
| `internal/state`   | Per-machine state, plus atomic file and symlink writes.                                                         |
| `internal/polka`   | Polka's own config (themes and fallbacks, presets).                                                             |
| `internal/utils`   | Small filesystem helpers.                                                                                       |

## License

Licensed under the [Apache License, Version 2.0](./LICENSE). If you redistribute polka, modified or not, include the [`NOTICE`](./NOTICE) file's attribution along with it, as the license requires.
