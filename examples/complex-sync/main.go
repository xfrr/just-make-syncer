package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/xfrr/just-make-sync/internal/filesync"

	just "github.com/xfrr/just-make-sync/internal/justfile"
	makefile "github.com/xfrr/just-make-sync/internal/makefile"
)

func main() {
	ctx := context.Background()
	workspace, err := os.MkdirTemp("", "just-make-sync-example-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(workspace)

	justfilePath := filepath.Join(workspace, "Justfile")
	makefilePath := filepath.Join(workspace, "Makefile")

	if err := os.WriteFile(justfilePath, []byte(complexJustfile()), 0644); err != nil {
		panic(err)
	}
	if err := os.WriteFile(makefilePath, []byte(seedMakefile()), 0644); err != nil {
		panic(err)
	}

	fmt.Println("== Complex Sync Example ==")
	fmt.Println("Workspace:", workspace)
	fmt.Println()

	fmt.Println("-- Initial Justfile --")
	fmt.Println(complexJustfile())

	if err := filesync.SyncJustToMake(ctx, justfilePath, makefilePath); err != nil {
		panic(err)
	}

	makefileBytes, err := os.ReadFile(makefilePath)
	if err != nil {
		panic(err)
	}
	generatedMakefile := string(makefileBytes)

	fmt.Println("-- Generated Makefile --")
	fmt.Println(generatedMakefile)

	makeModel, makeErrs := makefile.ParseString(ctx, generatedMakefile)
	fmt.Println("-- Parsed Makefile Summary --")
	fmt.Printf("Variables: %d\n", len(makeModel.Variables))
	fmt.Printf("Rules: %d\n", len(makeModel.Rules))
	fmt.Printf("Statements: %d\n", len(makeModel.Statements))
	if len(makeErrs) > 0 {
		fmt.Printf("Parse errors: %d\n", len(makeErrs))
		for i, parseErr := range makeErrs {
			fmt.Printf("  %d) %v\n", i+1, parseErr)
		}
	} else {
		fmt.Println("Parse errors: 0")
	}

	fmt.Println()
	fmt.Println("-- Just Parser Error Accumulation Demo --")
	_, justErrs := just.ParseString(ctx, brokenJustfile())
	fmt.Printf("Input lines: %d\n", len(strings.Split(strings.TrimSpace(brokenJustfile()), "\n")))
	fmt.Printf("Errors captured: %d\n", len(justErrs))
	for i, parseErr := range justErrs {
		fmt.Printf("  %d) %v\n", i+1, parseErr)
	}
}

func complexJustfile() string {
	return `# Global imports for shared recipes and env defaults
import "common.just" "ci/common.just"

# Variables consumed by multiple recipes
APP_NAME := syncer
BIN_DIR := ./bin
COVERFILE := "coverage.out"
GOFLAGS = -mod=mod

# Composite targets
all: lint test build

lint:
    go vet ./...

fmt:
    gofmt -w $(find . -name '*.go' -type f)

test: fmt
    go test ./... --cover --coverprofile={{COVERFILE}} --covermode=atomic

build: test
    mkdir -p {{BIN_DIR}}
    go build {{GOFLAGS}} -o {{BIN_DIR}}/{{APP_NAME}} ./cmd/syncer

coverage: test
    go tool cover -html={{COVERFILE}} -o coverage.html

clean:
    rm -rf {{BIN_DIR}} {{COVERFILE}} coverage.html
`
}

func seedMakefile() string {
	return `# Legacy makefile that will be replaced by sync
OLD = true
legacy:
	@echo "legacy target"
`
}

func brokenJustfile() string {
	return `BROKEN ?
    orphan command
import
not-a-valid-top-level-line
another-invalid line
`
}
