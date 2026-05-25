package makefile_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	makepkg "github.com/xfrr/just-make-sync/internal/makefile"
)

func TestParseString(t *testing.T) {
	tests := []struct {
		name             string
		input            string
		wantRules        int
		wantVars         int
		wantDirectives   int
		wantErrors       int
		wantFunctionName string
	}{
		{
			name: "success with directives and functions",
			input: `CC = gcc
SOURCES := $(wildcard src/*.c)
OBJECTS := $(patsubst src/%.c,build/%.o,$(SOURCES))
include config.mk
ifeq ($(OS),darwin)
LDFLAGS += -framework CoreFoundation
else
LDFLAGS += -lm
endif
all: $(OBJECTS)
	$(CC) -o app $(OBJECTS)
`,
			wantRules:        1,
			wantVars:         5,
			wantDirectives:   4,
			wantErrors:       0,
			wantFunctionName: "wildcard",
		},
		{
			name: "collects multiple errors",
			input: `BROKEN ?
	@echo orphan
else
endif
`,
			wantRules:      0,
			wantVars:       0,
			wantDirectives: 2,
			wantErrors:     2,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			model, errs := makepkg.ParseString(context.Background(), tc.input)

			require.NotNil(t, model)
			assert.Len(t, model.Rules, tc.wantRules)
			assert.Len(t, model.Variables, tc.wantVars)
			assert.Len(t, model.Directives, tc.wantDirectives)
			if tc.wantErrors == 0 {
				assert.Empty(t, errs)
			} else {
				assert.GreaterOrEqual(t, len(errs), tc.wantErrors)
			}

			if tc.wantFunctionName != "" {
				found := false
				for _, variable := range model.Variables {
					for _, fn := range variable.Value.Functions {
						if fn.Name == tc.wantFunctionName {
							found = true
							break
						}
					}
				}
				assert.True(t, found, "expected function %q to be parsed", tc.wantFunctionName)
			}

			if tc.wantErrors > 0 {
				joined := strings.Builder{}
				for _, err := range errs {
					joined.WriteString(err.Error())
					joined.WriteString("\n")
				}
				assert.Contains(t, joined.String(), "error")
			}
		})
	}
}

func TestDirectiveStringPhony(t *testing.T) {
	directive := &makepkg.Directive{
		Kind: makepkg.DirectivePhony,
		Arguments: []makepkg.Expression{
			{Raw: "build"},
			{Raw: "test"},
		},
	}

	assert.Equal(t, ".PHONY: build test", directive.String())
}

func TestRuleStringWithComments(t *testing.T) {
	rule := &makepkg.Rule{
		Targets:  []string{"build"},
		Comments: []string{"# Build app", "# Uses optimized flags"},
		Recipes:  []string{"go build ./...", "go test ./..."},
	}

	got := rule.String()
	assert.Contains(t, got, "# Build app\n# Uses optimized flags\nbuild:")
	assert.Contains(t, got, "\n\tgo build ./...\n\tgo test ./...")
}

func TestParseStringPhonyDirective(t *testing.T) {
	input := `.PHONY: build test
build:
	go build ./...
`

	model, errs := makepkg.ParseString(context.Background(), input)
	require.Empty(t, errs)

	require.NotNil(t, model)
	require.Len(t, model.Directives, 1)
	assert.Equal(t, makepkg.DirectivePhony, model.Directives[0].Kind)
	assert.Len(t, model.Directives[0].Arguments, 2)
}
