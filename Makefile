PREFIX  ?= /usr
DESTDIR ?=
SHARE   := $(DESTDIR)$(PREFIX)/share

.PHONY: all completions test lint install uninstall

all: completions

completions:
	bin/hyperspace completion bash > completions/hyperspace.bash
	bin/hyperspace completion zsh  > completions/_hyperspace
	bin/hyperspace completion fish > completions/hyperspace.fish

test:
	tests/smoke.sh

lint:
	bash -n bin/hyperspace tests/smoke.sh
	shellcheck bin/hyperspace tests/smoke.sh completions/hyperspace.bash

install:
	install -d $(SHARE)/hyperspace/bin
	cp -r --no-preserve=ownership config assets $(SHARE)/hyperspace/
	install -m755 bin/hyperspace bin/clip $(SHARE)/hyperspace/bin/
	install -d $(DESTDIR)$(PREFIX)/bin
	ln -sf ../share/hyperspace/bin/hyperspace $(DESTDIR)$(PREFIX)/bin/hyperspace
	install -Dm644 completions/hyperspace.bash $(SHARE)/bash-completion/completions/hyperspace
	install -Dm644 completions/_hyperspace     $(SHARE)/zsh/site-functions/_hyperspace
	install -Dm644 completions/hyperspace.fish $(SHARE)/fish/vendor_completions.d/hyperspace.fish
	install -Dm644 README.md                   $(SHARE)/doc/hyperspace/README.md
	install -Dm644 examples/config             $(SHARE)/doc/hyperspace/config.example
	install -Dm644 LICENSE                     $(SHARE)/licenses/hyperspace/LICENSE

uninstall:
	rm -rf $(SHARE)/hyperspace $(SHARE)/doc/hyperspace $(SHARE)/licenses/hyperspace
	rm -f $(DESTDIR)$(PREFIX)/bin/hyperspace $(SHARE)/bash-completion/completions/hyperspace \
	      $(SHARE)/zsh/site-functions/_hyperspace $(SHARE)/fish/vendor_completions.d/hyperspace.fish
