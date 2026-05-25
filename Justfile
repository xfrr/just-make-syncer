# This Justfile contains build and development commands for the Just-Make-Sync project. It is intended to be used with the `just` command runner for task automation.

COVERFILE := "coverage.out"

# Displays the available commands and their descriptions.
help:
    just --list

# Builds the binaries.
build: build-syncer

# Installs the binaries to the Go bin directory.
install: install-syncer

# Installs the syncer binary to the Go bin directory.
install-syncer: build-syncer 
    @cp bin/just-make-syncer $(go env GOPATH)/bin/
    @echo "just-make-syncer installed to $(go env GOPATH)/bin/"

# Builds the syncer binary and places it in the bin directory.
build-syncer:
    @go build -o bin/just-make-syncer ./cmd/syncer

# Runs the tests with coverage and generates a coverage profile.
test:
    @go test ./... --cover --coverprofile={{COVERFILE}} --covermode=atomic

# Generates an HTML report from the coverage profile.
coverage:
    @go tool cover -html={{COVERFILE}} -o coverage.html

# Runs the linter on the codebase.
lint:
    @golangci-lint run

# Cleans up the build artifacts and coverage files.
clean:
    @rm -rf bin/ {{COVERFILE}} coverage.html

