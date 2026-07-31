default:

# Run all generators
generate:
    go generate ./...

# Build
build:
    go build -v ./...

test:
    go test ./...

# Run tests with verbose output
test-v:
    go test -v ./...

# Lint
lint:
    go vet ./...
    golangci-lint run --verbose

# Tidy go modules
tidy:
    go mod tidy
