default:

# Run all generators
generate:
    go generate ./...
    go generate -C formfields ./...

# Build
build:
    go build -C formfields -v ./...

test:
    go test ./...
    go test -C formfields ./...

# Run tests with verbose output
test-v:
    go test -v ./...
    go test -v -C formfields ./...

# Lint
lint:
    go vet ./...
    golangci-lint run --verbose

# Tidy go modules
tidy:
    go mod tidy
    go mod tidy -C formfields

fmt:
    gofumpt -l -w -extra .
