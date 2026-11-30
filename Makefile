
#
# Simple Makefile for the todo Go project. Written once, owned by the
# project; do not regenerate it with cmt (cmt emits a Deno Makefile).
#
PROJECT = todo

PROGRAMS = todo

VERSION = $(shell grep '"version":' codemeta.json | cut -d\"  -f 4)

PREFIX = $(HOME)

build: version.go $(addprefix bin/,$(PROGRAMS))

version.go: codemeta.json
	cmt codemeta.json version.go about.md CITATION.cff

bin/todo: version.go $(shell find . -name '*.go' -not -name '*_test.go')
	mkdir -p bin
	CGO_ENABLED=0 go build -o bin/todo ./cmd/todo

test:
	go vet ./...
	go test ./...

install: build
	@for FNAME in $(PROGRAMS); do install -m 755 bin/$$FNAME $(PREFIX)/bin/$$FNAME; done

clean:
	rm -fr bin dist man testout

.PHONY: build test install clean
