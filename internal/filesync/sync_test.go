package filesync_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/xfrr/just-make-sync/internal/filesync"
	"github.com/xfrr/just-make-sync/internal/makefile"
)

func TestSyncJustToMake_SplitsCommandsAndAddsPhony(t *testing.T) {
	ctx := context.Background()
	tmpDir := t.TempDir()
	justfilePath := filepath.Join(tmpDir, "Justfile")
	makefilePath := filepath.Join(tmpDir, "Makefile")

	require.NoError(t, os.WriteFile(justfilePath, []byte(`build: lint
	go build ./...
	go test ./...

lint: fmt
`), 0644))

	require.NoError(t, filesync.SyncJustToMake(ctx, justfilePath, makefilePath))

	mkfs, err := makefile.ReadMakefile(ctx, makefilePath, makefile.NewDefaultParser())
	require.NoError(t, err)
	require.Len(t, mkfs.Rules, 2)

	var buildRule *makefile.Rule
	var lintRule *makefile.Rule
	for _, rule := range mkfs.Rules {
		if len(rule.Targets) == 0 {
			continue
		}
		switch rule.Targets[0] {
		case "build":
			buildRule = rule
		case "lint":
			lintRule = rule
		}
	}

	require.NotNil(t, buildRule)
	require.NotNil(t, lintRule)

	require.Len(t, buildRule.Recipes, 2)
	assert.Equal(t, []string{"go build ./...", "go test ./..."}, buildRule.Recipes)

	assert.Empty(t, lintRule.Recipes)

	require.Len(t, mkfs.Directives, 1)
	phony := mkfs.Directives[0]
	assert.Equal(t, makefile.DirectivePhony, phony.Kind)
	require.Len(t, phony.Arguments, 1)
	assert.Equal(t, "build", phony.Arguments[0].Raw)

	output := mkfs.String()
	require.NotEmpty(t, output)
	assert.True(t, strings.HasPrefix(output, ".PHONY:"), "expected .PHONY directive to be emitted first, got %q", output)
	assert.Contains(t, output, "build: lint")
	assert.Contains(t, output, "\n\tgo build ./...\n\tgo test ./...")
	assert.Contains(t, output, "\n\tgo test ./...\n\nlint: fmt")
}
