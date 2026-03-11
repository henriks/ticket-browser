GO ?= go
BINARY ?= browser

.DEFAULT_GOAL := build

.PHONY: all build compile run test clean

all: build

build:
	$(GO) build -o $(BINARY) .

compile: build

run: build
	./$(BINARY) $(ARGS)

test:
	$(GO) test ./...

clean:
	rm -f $(BINARY)
