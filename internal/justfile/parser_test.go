package justfile_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	justpkg "github.com/xfrr/just-make-sync/internal/justfile"
)

func TestParseString(t *testing.T) {
	tests := []struct {
		name           string
		input          string
		wantVars       int
		wantCommands   int
		wantImports    int
		wantDepsFor    string
		wantDepsCount  int
		minErrors      int
		containsInBody string
	}{
		{
			name: "success with variables imports recipes and deps",
			input: `import "common.just" extras.just
COVERFILE := "coverage.out"
MODE = dev

build: lint test
    go build ./...
    go test ./...
`,
			wantVars:       2,
			wantCommands:   1,
			wantImports:    2,
			wantDepsFor:    "build",
			wantDepsCount:  2,
			minErrors:      0,
			containsInBody: "go test ./...",
		},
		{
			name: "collects multiple syntax and structural errors",
			input: `BROKEN ?
    orphan command
import
unknown stuff
`,
			wantVars:      0,
			wantCommands:  0,
			wantImports:   0,
			minErrors:     3,
			wantDepsCount: 0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			model, errs := justpkg.ParseString(context.Background(), tc.input)

			require.NotNil(t, model)
			assert.Len(t, model.Vars, tc.wantVars)
			assert.Len(t, model.Commands, tc.wantCommands)
			assert.Len(t, model.Imports, tc.wantImports)
			if tc.wantDepsFor != "" {
				deps := model.Dependencies[tc.wantDepsFor]
				assert.Len(t, deps, tc.wantDepsCount)
			}

			if tc.minErrors == 0 {
				assert.Empty(t, errs)
			} else {
				assert.GreaterOrEqual(t, len(errs), tc.minErrors)
			}

			if tc.containsInBody != "" {
				body := model.Commands[tc.wantDepsFor]
				assert.Contains(t, body, tc.containsInBody)
			}
		})
	}
}

func TestParseString_PreservesCommentsForAdjacentRecipe(t *testing.T) {
	input := `# Build binary
# Uses release flags
build:
	go build ./...

# This comment should not attach to test because of blank line above

test:
	go test ./...
`

	model, errs := justpkg.ParseString(context.Background(), input)
	require.Empty(t, errs)
	require.NotNil(t, model)

	buildComments := model.Comments["build"]
	require.Len(t, buildComments, 2)
	assert.Equal(t, "# Build binary", buildComments[0])
	assert.Equal(t, "# Uses release flags", buildComments[1])

	testComments := model.Comments["test"]
	assert.Empty(t, testComments)
}
