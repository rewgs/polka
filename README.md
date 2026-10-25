## brainstorm

Most of my dotfiles setup scripts do the following:

- Check for a `./dots/<host>` directory that matches the current host.
    - If one exists, it uses that. Note: need to be able to override this via a cli arg.
    - If one does not exist, it lists the ones that are present, asks if you want to use one as a base, or make a new one (this simply results in a new, empty directory with the host's name).
        - If you make a new one, it will ask if you want to copy or just use (i.e. symlink to) the specified config.

It'd be nice to just be able to run an executable: `polka`. A config file would specify any and all possible options; those that aren't will by checked when run (unless the `--skip-missing` cli arg is supplied or the config specifies `skip-missing: true`)

## config

```
preset: name, or Ask: If <name>, that preset will be used when run. If Ask, setup will ask the user which preset to use.
skip-missing <bool (default: true)>: If true, options not explicitly set in the config file will be asked.
```

## cli

```
polka
    dot
        new: Create scaffold for new app dotfiles
            -n, --name <name>
            -p, --path <path>

        setup <path>: Set up the specified application
            -r, --recursive: Looks for polka.json files and runs configuration setup recursively.
            -C, --ignore-config: Ignores the polka config file; only runs with cli args.
            -s, --setup-file: Specify which setup file to use. If not specified, polka will infer which one to run.
```

## for now

For now, let's build exactly what I need:

- A `polka` binary.
- More or less replaces `setup.sh` files. But for now, let's just have it run these files if present.
    - I'll have to write simplified scripts without the machine-selection functionality. Though, maybe it's an opportunity to just refactor them so that functionality is more easily removed...
- This binary generalizes and handles the machine-selection functionality.
- Assumes a `dots` directory.

## basic example

```bash
# Assuming I'm running this in the dotfiles directory.
polka dot new --name neovim path .
```

This runs the following:

```go
dot := NewDot("neovim", pwd)
err := dot.Init()
```
