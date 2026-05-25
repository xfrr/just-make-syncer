package filesync

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewSyncCmd_DefaultPaths(t *testing.T) {
	cmd := NewSyncCmd()

	assert.Equal(t, "Justfile", cmd.justfilePath)
	assert.Equal(t, "Makefile", cmd.makefilePath)
}

func TestSyncCmd_Execute_WithCustomPaths(t *testing.T) {
	tmpDir := t.TempDir()
	justfilePath := filepath.Join(tmpDir, "Project.just")
	makefilePath := filepath.Join(tmpDir, "Project.mk")

	require.NoError(t, os.WriteFile(justfilePath, []byte(`build:
	go build ./...
`), 0644))

	cmd := NewSyncCmd()
	cmd.SetArgs([]string{"--justfile", justfilePath, "--makefile", makefilePath})

	err := cmd.ExecuteContext(context.Background())
	require.NoError(t, err)

	makefileBytes, err := os.ReadFile(makefilePath)
	require.NoError(t, err)
	makefileContent := string(makefileBytes)

	assert.Contains(t, makefileContent, ".PHONY: build")
	assert.Contains(t, makefileContent, "build:")
	assert.Contains(t, makefileContent, "\n\tgo build ./...")
}

func TestSyncCmd_Execute_WithShortFlagAliases(t *testing.T) {
	tmpDir := t.TempDir()
	justfilePath := filepath.Join(tmpDir, "Alias.just")
	makefilePath := filepath.Join(tmpDir, "Alias.mk")

	require.NoError(t, os.WriteFile(justfilePath, []byte(`lint:
	go test ./...
`), 0644))

	cmd := NewSyncCmd()
	cmd.SetArgs([]string{"-j", justfilePath, "-m", makefilePath})

	err := cmd.ExecuteContext(context.Background())
	require.NoError(t, err)

	makefileBytes, err := os.ReadFile(makefilePath)
	require.NoError(t, err)
	makefileContent := string(makefileBytes)

	assert.Contains(t, makefileContent, ".PHONY: lint")
	assert.Contains(t, makefileContent, "lint:")
	assert.Contains(t, makefileContent, "\n\tgo test ./...")
}
