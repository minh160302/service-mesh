.PHONY: build test coverage lint

build:
	go build .

test:
	go test ./...

coverage:
	./coverage/coverage.sh

lint:
	golangci-lint run

fix:
	golangci-lint run --fix

clean:
	go clean -cache

run:
	go run .

all: clean build test coverage