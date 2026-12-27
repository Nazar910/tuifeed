.PHONY: build-check lint lint-fix test

build-check:
	go build -o /dev/null ./app

lint:
	go tool golangci-lint run ./...

lint-fix:
	go tool golangci-lint run --fix ./...

test:
	go test -race ./...

