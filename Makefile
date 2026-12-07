GO ?= go
# Install where `go install` would: $GOBIN if set, else $GOPATH/bin.
BINDIR ?= $(or $(shell $(GO) env GOBIN),$(shell $(GO) env GOPATH)/bin)
BINARY := build/git-desk

.PHONY: build install

build:
	mkdir -p build
	CGO_ENABLED=0 $(GO) build -o "$(BINARY)" .

install: build
	install -d "$(BINDIR)"
	install -m 0755 "$(BINARY)" "$(BINDIR)/git-desk"
