BINDIR ?= $(or $(shell go env GOBIN),$(HOME)/bin)
VERSION ?= dev
LDFLAGS = -s -w -X main.version=$(VERSION)
TARGETS = darwin/arm64 darwin/amd64 linux/amd64 linux/arm64 windows/amd64 windows/arm64

.PHONY: build install test dist

build:
	go build -trimpath -ldflags='$(LDFLAGS)' -o out/dartgo ./cmd/dartgo

install:
	mkdir -p '$(BINDIR)'
	go build -trimpath -ldflags='$(LDFLAGS)' -o '$(BINDIR)/dartgo$(shell go env GOEXE)' ./cmd/dartgo
	@echo installed '$(BINDIR)/dartgo'

test:
	go vet ./... && go test -race ./... && test -z "$$(gofmt -l .)"

# dist/dartgo-<os>-<arch>.tar.gz for every target, and dist/checksums.txt.
dist:
	rm -rf dist && mkdir dist
	set -e; for t in $(TARGETS); do \
	  os=$${t%/*}; arch=$${t#*/}; d=dartgo-$$os-$$arch; exe=; [ $$os != windows ] || exe=.exe; mkdir dist/$$d; \
	  CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch go build -trimpath -ldflags='$(LDFLAGS)' -o dist/$$d/dartgo$$exe ./cmd/dartgo; \
	  cp LICENSE THIRD_PARTY_NOTICES README.md dist/$$d/; \
	  tar -C dist -czf dist/$$d.tar.gz $$d; rm -r dist/$$d; \
	done
	cd dist && shasum -a 256 *.tar.gz > checksums.txt
