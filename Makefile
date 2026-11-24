.PHONY: format test test-race check

# Format all Go files in the project
format:
	gofmt -s -w .

# Run unit tests with coverage report (generates coverage.out and coverage.html)
test:
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

# Run tests with race condition detector enabled
test-race:
	go test -race -v ./...

# Run golangci-lint with configured rules (including wsl_v5)
check:
	golangci-lint run ./...