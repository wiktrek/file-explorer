PREFIX ?= $(HOME)/.local
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)

.PHONY: build install uninstall test
build:
	go build -trimpath -ldflags "-X main.version=$(VERSION)" -o tfe .

install: build
	mkdir -p "$(DESTDIR)$(PREFIX)/bin"
	install -m755 tfe "$(DESTDIR)$(PREFIX)/bin/tfe"

uninstall:
	rm -f "$(DESTDIR)$(PREFIX)/bin/tfe"

test:
	go test ./...
