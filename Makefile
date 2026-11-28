BINDIR ?= $(or $(shell go env GOBIN),$(HOME)/bin)

.PHONY: build install test

build:
	go build -trimpath -ldflags='-s -w' -o out/dartgo ./cmd/dartgo

install:
	mkdir -p '$(BINDIR)'
	go build -trimpath -ldflags='-s -w' -o '$(BINDIR)/dartgo' ./cmd/dartgo
	@echo installed '$(BINDIR)/dartgo'

test:
	go vet ./... && go test -race ./... && test -z "$$(gofmt -l .)"
