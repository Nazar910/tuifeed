.PHONY: lint lint-fix

lint:
	go tool golangci-lint run ./...

lint-fix:
	go tool golangci-lint run --fix ./...
