# polka: run `make help` for targets.

BIN     := polka
BUILD   := bin/$(BIN)
PREFIX  ?= $(HOME)/.local
BINDIR  ?= $(PREFIX)/bin
GO      ?= go

.DEFAULT_GOAL := build

.PHONY: help build install uninstall test vet fmt fmt-check check clean

help: ## Show this help.
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F ':.*## ' '{printf "  %-10s %s\n", $$1, $$2}'

build: ## Build bin/polka.
	$(GO) build -o $(BUILD) ./cmd

install: build ## Install to ~/.local/bin (set PREFIX= or BINDIR= to change).
	mkdir -p $(BINDIR)
	install -m 755 $(BUILD) $(BINDIR)/$(BIN)

uninstall: ## Remove the installed binary (same PREFIX=/BINDIR= as install).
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
