.PHONY: format test test-race check sync run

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

# Run one-off data sync for the last 2 days
sync:
	go run ./cmd/sync -days 2

# Start the web server
run:
	go run ./cmd/server