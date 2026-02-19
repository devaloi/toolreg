.PHONY: build test lint clean run

build:
	go build ./...

test:
	go test -race ./...

lint:
	golangci-lint run

clean:
	rm -f toolreg
	go clean

run: build
	go run ./cmd/toolreg/

install:
	go install ./cmd/toolreg/
