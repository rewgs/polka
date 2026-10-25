## brainstorm

Most of my dotfiles setup scripts do the following:

- Check for a `./dots/<host>` directory that matches the current host.
    - If one exists, it uses that. Note: need to be able to override this via a cli arg.
    - If one does not exist, it lists the ones that are present, asks if you want to use one as a base, or make a new one (this simply results in a new, empty directory with the host's name).
        - If you make a new one, it will ask if you want to copy or just use (i.e. symlink to) the specified config.

It'd be nice to just be able to run an executable: `polka`.

<!-- TODO: It'd be cute if polka.json was .dot instead ("dot dot" lmao). -->

A config file, `polka.json`, could exist in each applications' dotfiles dir, and would specify any and all possible options.

## config

```json
{
    "name": "name",

    // Like package.json files, these can be called from the command line.
    // The only one that is required is "setup," which runs the specified file for the specified OS.
    // OS options: darwin, linux, unix (darwin + linux), windows
    // If the OS option is excluded and it's simply written as e.g. `"setup": "setup.py"`,
    // that one script will be used on all operating systems.
    "scripts": {
        "setup": {
            "unix": "setup.sh",
            "windows": "setup.ps1"
        },
    }
```

## cli

```
polka
    dot
        new: Create scaffold for new app dotfiles
            -n, --name <name>
            -p, --path <path>
            -t, --from-template <name>
            -d, --dir-per-host <boolean>: Creates a subdirectory in the dots directory for the current host.
        setup <path>: Set up the specified application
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
