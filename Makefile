# Makefile for mesa-g -- a small Xerox Mesa interpreter in Go

BINARY  := mesa
PKG     := .
FILE    ?= samples/HelloWorld.mesa
SAMPLES := $(wildcard samples/*.mesa)

.DEFAULT_GOAL := build

.PHONY: all build run samples test fmt vet check clean install help

## all: format, vet, test, then build
all: fmt vet test build

## build: compile the interpreter into ./$(BINARY)
build:
	go build -o $(BINARY) $(PKG)

## run: build, then run one program (use FILE=path/to/prog.mesa)
run: build
	./$(BINARY) $(FILE)

## samples: build, then run every program in samples/
samples: build
	@for f in $(SAMPLES); do \
		echo "== $$f =="; \
		./$(BINARY) $$f; \
		echo; \
	done

## test: run the Go test suite
test:
	go test ./...

## fmt: gofmt-format all sources
fmt:
	gofmt -w .

## vet: run go vet
vet:
	go vet ./...

## check: fmt, vet and test together
check: fmt vet test

## install: install the binary into $GOBIN / GOPATH bin
install:
	go install $(PKG)

## clean: remove build and test artifacts
clean:
	rm -f $(BINARY)
	go clean -testcache

## help: list available targets
help:
	@echo "Targets:"
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/## /  /'
	@echo
	@echo "Variables:"
	@echo "  FILE=<path>   program for 'make run' (default: $(FILE))"
