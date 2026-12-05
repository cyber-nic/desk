GO ?= go
BINDIR ?= /home/ndelorme/go/bin
BINARY := build/git-desk

.PHONY: build deploy

build:
	mkdir -p build
	CGO_ENABLED=0 $(GO) build -o "$(BINARY)" .

install: build
	install -d "$(BINDIR)"
	install -m 0755 "$(BINARY)" "$(BINDIR)/git-desk"
