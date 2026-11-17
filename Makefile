PREFIX  ?= /usr
DESTDIR ?=
SHARE   := $(DESTDIR)$(PREFIX)/share
VERSION := $(shell sed -n 's/^var Version = "\(.*\)"/\1/p' internal/core/env.go)
LDFLAGS := -s -w -X main.version=$(VERSION)
BIN     := build/hyperspace
LUA     ?= lua

.PHONY: help build completions test test-go test-smoke test-equiv lint fmt run install uninstall vendor-hash clean

help: ## list targets
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  \033[1;38;2;31;138;138m%-12s\033[0m %s\n", $$1, $$2}'

$(BIN):
	go build -trimpath -ldflags "$(LDFLAGS)" -o $(BIN) ./cmd/hyperspace

build: ## compile build/hyperspace
	go build -trimpath -ldflags "$(LDFLAGS)" -o $(BIN) ./cmd/hyperspace

completions: build ## regenerate completions/ from the CLI
	$(BIN) completion bash > completions/hyperspace.bash
	$(BIN) completion zsh  > completions/_hyperspace
	$(BIN) completion fish > completions/hyperspace.fish

test: test-go test-equiv test-smoke ## run every test

test-go: ## Go unit + headless TUI tests
	go test ./...

test-equiv: ## modular hypr config makes the same Hyprland calls as the legacy one
	@mkdir -p build
	$(LUA) tests/hlmock.lua tests/legacy-hyprland.lua > build/legacy.calls
	$(LUA) tests/hlmock.lua config/hypr/hyprland.lua > build/modular.calls
	diff -u build/legacy.calls build/modular.calls
	cmp internal/hypr/assets/loader.lua config/hypr/hyperspace/loader.lua

test-smoke: build ## CLI smoke tests in a throwaway $$HOME
	tests/smoke.sh

lint: ## gofmt, go vet, shellcheck
	@test -z "$$(gofmt -l cmd internal)" || { gofmt -l cmd internal; exit 1; }
	go vet ./...
	bash -n bin/clip tests/smoke.sh completions/hyperspace.bash
	shellcheck tests/smoke.sh completions/hyperspace.bash

fmt: ## gofmt -w
	gofmt -w cmd internal

run: build ## open the TUI from the checkout
	$(BIN)

install: $(BIN) ## install to $(DESTDIR)$(PREFIX) (run make build first)
	install -Dm755 $(BIN) $(DESTDIR)$(PREFIX)/bin/hyperspace
	install -d $(SHARE)/hyperspace/bin
	cp -r --no-preserve=ownership config assets $(SHARE)/hyperspace/
	install -m755 bin/clip $(SHARE)/hyperspace/bin/
	install -Dm644 completions/hyperspace.bash $(SHARE)/bash-completion/completions/hyperspace
	install -Dm644 completions/_hyperspace     $(SHARE)/zsh/site-functions/_hyperspace
	install -Dm644 completions/hyperspace.fish $(SHARE)/fish/vendor_completions.d/hyperspace.fish
	install -Dm644 README.md                   $(SHARE)/doc/hyperspace/README.md
	install -Dm644 LLM.md                      $(SHARE)/doc/hyperspace/LLM.md
	install -Dm644 examples/config             $(SHARE)/doc/hyperspace/config.example
	install -Dm644 LICENSE                     $(SHARE)/licenses/hyperspace/LICENSE

uninstall: ## remove an installation
	rm -rf $(SHARE)/hyperspace $(SHARE)/doc/hyperspace $(SHARE)/licenses/hyperspace
	rm -f $(DESTDIR)$(PREFIX)/bin/hyperspace $(SHARE)/bash-completion/completions/hyperspace \
	      $(SHARE)/zsh/site-functions/_hyperspace $(SHARE)/fish/vendor_completions.d/hyperspace.fish

vendor-hash: ## recompute vendorHash in flake.nix (no nix needed)
	python3 -I tests/vendor-hash.py

clean: ## remove build output
	rm -rf build
