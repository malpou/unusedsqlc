.PHONY: test build install clean lint fmt

# Default target
all: test build

# Run tests
test:
	go test -v -coverprofile=coverage.out .

# Build the CLI tool
build:
	go build -o bin/unusedsqlc ./cmd/unusedsqlc

# Install the CLI tool globally
install:
	go install ./cmd/unusedsqlc

# Clean build artifacts
clean:
	rm -rf bin/
	rm -f coverage.out

# Run linters
lint:
	go vet ./...
	golangci-lint run || true

# Format code
fmt:
	go fmt ./...
	gofmt -w -s .

# Run tests with coverage report
coverage: test
	go tool cover -html=coverage.out

# Run example on fixtures
example:
	go run cmd/unusedsqlc/main.go -dir fixtures/basic -verbose