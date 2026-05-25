.PHONY: build-syncer clean coverage help install-syncer lint test
COVERFILE = "coverage.out"
# Builds the binaries.
build: build-syncer

# Builds the syncer binary and places it in the bin directory.
build-syncer:
	@go build -o bin/just-make-syncer ./cmd/syncer

# Cleans up the build artifacts and coverage files.
clean:
	@rm -rf bin/ {{COVERFILE}} coverage.html

# Generates an HTML report from the coverage profile.
coverage:
	@go tool cover -html={{COVERFILE}} -o coverage.html

# Displays the available commands and their descriptions.
help:
	just --list

# Installs the binaries to the Go bin directory.
install: install-syncer

# Installs the syncer binary to the Go bin directory.
install-syncer: build-syncer
	@cp bin/just-make-syncer $(go env GOPATH)/bin/
	@echo "just-make-syncer installed to $(go env GOPATH)/bin/"

# Runs the linter on the codebase.
lint:
	@golangci-lint run

# Runs the tests with coverage and generates a coverage profile.
test:
	@go test ./... --cover --coverprofile={{COVERFILE}} --covermode=atomic