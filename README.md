# polka

**A half-step toward a declarative environment.**

The polka is often said to get its name from the Czech _půlka_, "half", after the dance's quick half-steps. That's a fair description of this polka, too. It's a half-step toward what Nix gives you: describe your setup in files, keep them in git, and have any machine
brought into line with them. It stops well short of the rest. There's no store, no hashing, no new language, and no rebuilding your system. Your apps keep their own config files, in their own formats, and your package manager keeps its job. What you give up is Nix's guarantee of exact reproducibility.

## Why it exists

Most dotfiles managers assume one config per app. My dotfiles don't fit that: I often have separate configs for different computers (I like computers and thus have many). I kept solving the same problems over and over: how to separate config data specific to one machine from config data shared by all of them, re-using configs from other machines, etc. Changing themes for Neovim and Hyprland and Kitty and so on and so on became an increasingly time-consuming process.

Polka turns those chores into data: each app gets a small `dot.json` saying what it needs, and polka does it.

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

## Contents

- [Status](#status)
- [Install](#install)
- [Dotfiles layout](#dotfiles-layout)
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
| Per-host config lookup ("this machine has no config; use or copy another host's?")        | **Works.** Used by `polka theme`. Not yet by setup.                                 |
| `polka setup` (run each app's setup, replacing the `setup.sh` scripts)                    | **Not implemented.** The command exists but does nothing.                           |
| Presets in polka's config (named groups of apps per platform)                             | **Not implemented.** They're parsed, but nothing uses them yet.                     |
| `polka dot new` (scaffold a new app directory)                                            | **Not implemented.** The command and flags exist but do nothing.                    |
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

Polka only looks at directories directly inside the dotfiles directory that contain a `dot.json`. The rest of each app's layout is up to you; `dot.json` says where things are.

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

Options for `polka theme` itself (they go before the subcommand):
  --config <file>   polka's config (default: ~/.config/polka.json)
  --dotfiles <dir>  the dotfiles directory
  --host <name>     act as another host, e.g. `polka theme --host rewgs-arch set onedark -n`
```

### The idea: a theme is a file in the app's own format

Polka never generates an app's config, and it doesn't use a universal color format. A theme for kitty is a kitty config file, a theme for tmux is a tmux config file, and so on. Each app loads it through its **own** include, import or theme mechanism, so the app's config stays normal and doesn't know polka exists. All polka does is:

1. point each theme layer at the right file, and
2. run the app's normal reload command (a signal, `hyprctl reload`, `tmux source-file`, ...).

### Layers

Each app has up to three layers per theme, applied in order. Later layers win.

| Layer    | Purpose                                   |
| -------- | ----------------------------------------- |
| `base`   | The theme itself. Required.               |
| `common` | Your tweaks to that theme, on every host. |
| `host`   | Your tweaks to that theme, on one host.   |

An override contains only what it changes, so you can retheme one color in one part of one app on one machine: one line in one file.

### Strategies: how the layers reach the app

Different apps can combine files in different ways, so each app's `dot.json` picks a strategy:

| Strategy | What polka does                                                                                                                                                                              | For apps that...                                        | Examples                                                               |
| -------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------- | ---------------------------------------------------------------------- |
| `link`   | Symlinks each layer into the target directory as `<layer><ext>` (`base.conf`, `common.conf`, `host.conf`). A layer with no file links to an empty file. The app's config includes all three. | can include files, with later values winning            | kitty, ghostty, tmux, wezterm, neovim, Hyprland, fuzzel, wayle, waybar |
| `concat` | Writes the layers that exist, in order, into one target file.                                                                                                                                | can't include files, but let later keys win             | btop, WeeChat                                                          |
| `copy`   | Copies the last layer that exists to the target file.                                                                                                                                        | can do neither (e.g. TOML, which forbids repeated keys) | (planned: Halloy)                                                      |

Links and files are always replaced atomically (written under a temporary name, then renamed), and never by writing through an existing symlink.

### Which host's overrides?

`{host}` in a layer path is the host whose overrides apply. Polka picks it like this:

1. **Apps without per-host configs** (no `hosts` in `dot.json`): this machine's hostname.
2. This machine's own host directory, if it has one.
3. A **saved choice**: an earlier answer from step 4, kept in `~/.local/state/polka/hosts.json`, if that directory still exists.
4. **Ask** which host's config to use instead, either as-is (the answer is saved) or as a copy (it becomes this host's own). Polka only asks from an interactive terminal, and never during a dry run.
5. Otherwise, skip the host layer and say so. A theme switch run from a keybind or script never hangs on a question.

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
    "scripts": { "setup": "scripts/setup.sh" },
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
include ~/.local/state/polka/theme/kitty/base.conf
include ~/.local/state/polka/theme/kitty/common.conf
include ~/.local/state/polka/theme/kitty/host.conf
```

Reload commands should be no-ops when the app isn't running (hence `; true`). Otherwise every switch reports a failed reload.

## `dot.json` reference

All paths are relative to the app's directory unless noted otherwise.

| Field                 | Type                               | Description                                                                                                                                                                                                     |
| --------------------- | ---------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `name`                | string                             | The app's name. Defaults to the directory name.                                                                                                                                                                 |
| `exe`                 | string                             | The executable, if it isn't `name` (e.g. `nvim` for `neovim`). Used to tell whether the app is installed.                                                                                                       |
| `hosts`               | string                             | The directory holding one subdirectory per host, e.g. `"config"` or `"config/lua/machines"`. Omit if the app has no per-host configs. Subdirectories named `common` or `themes`, and hidden ones, aren't hosts. |
| `scripts.setup`       | string, or object                  | The setup script: one for every OS (`"scripts/setup.sh"`), or one per OS (`{"darwin": "scripts/setup.sh", "linux": "scripts/setup.sh", "windows": "scripts/setup.ps1"}`). Not run by anything yet.              |
| `theme.strategy`      | `"link"` \| `"concat"` \| `"copy"` | How the layers reach the app (see [Strategies](#strategies-how-the-layers-reach-the-app)).                                                                                                                      |
| `theme.layers.base`   | string                             | The theme file. Required. Must contain `{theme}`, and not `{host}`. The app has a theme exactly when this file exists for it.                                                                                   |
| `theme.layers.common` | string                             | Optional. Must contain `{theme}`.                                                                                                                                                                               |
| `theme.layers.host`   | string                             | Optional. Must contain `{theme}`; usually contains `{host}`.                                                                                                                                                    |
| `theme.target`        | string                             | `link`: the directory for the pointers. `concat`/`copy`: the file to write. May be absolute, start with `~/`, or be relative to the app's directory, and may contain `{host}`.                                  |
| `theme.reload`        | string                             | Optional. A shell command (run with `sh`, from the app's directory) that makes running instances pick up the change.                                                                                            |

Polka validates the whole file and reports every problem at once.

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
| `presets`           | Named lists of apps per platform, for `polka setup`. Parsed, not used yet.                                                                                                         |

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

- **`polka setup`:** run each app's setup from `dot.json`, choosing the script by OS. Then absorb the per-host logic every `setup.sh` re-implements: find `config/<host>`, or ask whether to use or copy another host's config. That part is already written (`internal/hostdir`) and used by `polka theme`. The goal is setup scripts with no host-selection code at all, and eventually none for the simple "symlink `config/<host>` to `~/.config/<app>`" case.
- **Presets:** `polka setup --preset <name>` sets up a named group of apps from polka's config, filtered by platform. With no preset, a preset named `default` is used if there is one; otherwise every app with a `dot.json`.
- **`polka dot new`:** scaffold a new app directory (`config/`, `README.md`, a starter `dot.json`), optionally with a directory for this host and theme files.
- **`polka dot <command>`:** commands that act on one app (one dot), e.g.:
    - `setup`: set the app up (link its config, etc.).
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
        The command name maps to the file or directory, so `dot.json` would only need `scripts` entries to override the convention, e.g. per OS or for an unusual name. The dotfiles already keep their scripts this way; what's left is the commands (and dropping `scripts.setup` from `dot.json`).
    - Still to decide:
        - **Argument order:** `polka dot setup kitty` vs. `polka dot kitty setup`.
        - **Picking within a directory:** how `polka dot <app> install` chooses one script from `scripts/install/` (OS, available package manager, a preference in polka's config, `--method`).
        - **Unknown commands:** whether any script in `scripts/` becomes a command (`polka dot <app> <anything>`, like `package.json` scripts), or only known ones.
- **Copied (not linked) configs, for apps that rewrite their own files.** WeeChat saves its whole config on exit, so in git its tracked files change on every theme switch; btop, fish (`fish_variables`), Karabiner, and most GUI editors behave the same way. For these apps, polka would **copy** the tracked files into place instead of symlinking them, and sync the two sides on request (the chezmoi model):
    - **Declared in the app's own `dot.json`** (decided). The tracked files stay in the app's folder (e.g. `weechat/config/`); a new section says to copy them, where to, and how to sync. A sketch:
        ```json
        "sync": {
            "src": "config",
            "dst": "~/.config/weechat",
            "exclude": ["sec.conf", "logs/", "weechat.log"],
            "before_pull": "scripts/save.sh",
            "after_push": "scripts/reload.sh"
        }
        ```
    - **Commands** (sketch): setup copies the tracked files into place on a fresh machine (if a live copy already exists and differs, it shows the difference instead of overwriting). `push` copies the repo's version to the live copy, `pull` copies live changes back for committing, and `diff`/`status` show what differs and which side changed. These could be per-dot commands (`polka dot weechat pull`).
    - **Last-synced copy:** polka keeps a copy of the files as of the last sync in its state folder, so it can tell which side changed. If only one changed, it copies it over.
    - **Hooks:** apps that keep settings in memory need a step around syncing. WeeChat needs `/save` before `pull`, so the file is current, and `/reload` after `push`, so it doesn't overwrite the new file on exit. That's what `before_pull`/`after_push` are for, and they fit the `scripts/` convention above.
    - **Themes stay out of git:** with copies, `/theme apply` only touches the live copy, which ends the WeeChat quirk. But `pull` must then keep the repo's values for theme-controlled settings, or it would capture whatever colors are active. The theme files already list exactly which options those are.
    - **Secrets never sync** (e.g. WeeChat's `sec.conf`).
    - Still to decide:
        - **Both sides changed:** refuse and show a diff, or attempt a three-way merge (`git merge-file`) using the last-synced copy as the base.
        - **Scope:** WeeChat first, or WeeChat and btop together (btop has the same rewrite-on-exit behavior).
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
| `internal/dot`     | `dot.json` loading/validation (`config.go`), and discovery of every `<dotfiles>/*/dot.json` (`discover.go`).    |
| `internal/hostdir` | Per-host config lookup, and the use-or-copy prompt (`prompt.go`; the `Prompter` interface keeps it testable).   |
| `internal/theme`   | Turns a dot plus a theme into a plan of actions (`theme.go`), and runs a switch across every dot (`switch.go`). |
| `internal/state`   | Per-machine state, plus atomic file and symlink writes.                                                         |
| `internal/polka`   | Polka's own config (themes and fallbacks, presets).                                                             |
| `internal/utils`   | Small filesystem helpers.                                                                                       |

## License

Licensed under the [Apache License, Version 2.0](./LICENSE). If you redistribute polka, modified or not, include the [`NOTICE`](./NOTICE) file's attribution along with it, as the license requires.
