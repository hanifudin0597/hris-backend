.PHONY: run build clean test tidy

# Run the application
run:
	go run cmd/api/main.go

# Build the application
build:
	go build -o bin/hris-backend cmd/api/main.go

# Clean build artifacts
clean:
	rm -rf bin/

# Run tests
test:
	go test -v ./...

# Tidy go modules
tidy:
	go mod tidy

# Install dependencies
deps:
	go mod download

# Run with hot reload (requires air)
dev:
	air

# Generate swagger docs (if using swag)
swagger:
	swag init -g cmd/api/main.go -o docs

# Format code
fmt:
	go fmt ./...

# Lint code (requires golangci-lint)
lint:
	golangci-lint run
