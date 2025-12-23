.PHONY: build test coverage lint

build:
	go build .

test:
	go test ./...

coverage:
	./coverage/coverage.sh
	
lint:
	golangci-lint run

clean:
	go clean -cache

all: clean build test coverage