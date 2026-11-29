# polka: run `make help` for targets.

BIN     := polka
BUILD   := bin/$(BIN)
PREFIX  ?= $(HOME)/.local
BINDIR  ?= $(PREFIX)/bin
GO      ?= go

# Launcher entry (Linux only): one .desktop file named LAUNCHER_WORD. Type it in fuzzel (or
# any app launcher), press enter, and pick a theme from a menu shown with LAUNCHER_MENU (any
# dmenu-style command: fuzzel --dmenu, rofi -dmenu, wofi --dmenu, ...). DESKTOP=0 skips it.
DESKTOP       ?= 1
LAUNCHER_WORD ?= theme
LAUNCHER_MENU ?= fuzzel --dmenu --prompt '$(LAUNCHER_WORD): '
APPS_DIR      ?= $(or $(XDG_DATA_HOME),$(HOME)/.local/share)/applications

# True on Linux with DESKTOP=1.
want_desktop = [ "$(DESKTOP)" = 1 ] && [ "$$(uname -s)" = Linux ]

.DEFAULT_GOAL := build

.PHONY: help build install uninstall test vet fmt fmt-check check clean

help: ## Show this help.
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F ':.*## ' '{printf "  %-10s %s\n", $$1, $$2}'

build: ## Build bin/polka.
	$(GO) build -o $(BUILD) ./cmd/polka

install: build ## Install to ~/.local/bin, plus a launcher entry (see the variables at the top).
	mkdir -p $(BINDIR)
	install -m 755 $(BUILD) $(BINDIR)/$(BIN)
	@if $(want_desktop); then \
		$(BINDIR)/$(BIN) theme desktop --word "$(LAUNCHER_WORD)" --menu "$(LAUNCHER_MENU)" --dir "$(APPS_DIR)" \
			|| echo "warning: couldn't write the launcher entry (no dotfiles found?); run \`polka theme desktop\` later"; \
	fi

uninstall: ## Remove the installed binary and launcher entry (same variables as install).
	@if $(want_desktop) && [ -x $(BINDIR)/$(BIN) ]; then \
		$(BINDIR)/$(BIN) theme desktop --remove --dir "$(APPS_DIR)"; \
	fi
	rm -f $(BINDIR)/$(BIN)

test: ## Run the tests.
	$(GO) test ./...

vet: ## Run go vet.
	$(GO) vet ./...

fmt: ## Format the code with gofmt.
	gofmt -w .

fmt-check: ## Fail if any file isn't gofmt-formatted.
	@out=$$(gofmt -l .); if [ -n "$$out" ]; then echo "Not gofmt-formatted:"; echo "$$out"; exit 1; fi

check: fmt-check vet test ## Everything CI would run: fmt-check, vet, test.

clean: ## Remove build output.
	rm -rf bin
