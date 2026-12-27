GOLANGCI := go tool golangci-lint

.DEFAULT_GOAL := check
.PHONY: check build-check lint lint-fix test build-release

check: build-check lint test
	@echo "✓ compile + lint passed + test passed"

build-check:
	go build -o /dev/null ./app

lint:
	${GOLANGCI} run ./...

lint-fix:
	${GOLANGCI} run --fix ./...

test:
	go test -race -timeout=5s ./...

build-release:
	go build -trimpath -ldflags="-s -w" -o bin/tuifeed ./app

