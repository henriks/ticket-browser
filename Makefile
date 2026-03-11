BINARY := ticket-browser

.PHONY: build run test

build:
	go build -o $(BINARY) .

run: build
	./$(BINARY) $(ARGS)

test:
	go test ./...
