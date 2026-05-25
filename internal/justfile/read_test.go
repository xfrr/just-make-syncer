package justfile_test

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	justpkg "github.com/xfrr/just-make-sync/internal/justfile"
)

type parserStub struct {
	model *justpkg.Justfile
	err   error
}

func (p parserStub) ParseFile(_ context.Context, _ io.Reader) (*justpkg.Justfile, error) {
	return p.model, p.err
}

type detailedParserStub struct {
	model *justpkg.Justfile
	errs  []error
}

func (p detailedParserStub) ParseFile(_ context.Context, _ io.Reader) (*justpkg.Justfile, error) {
	return p.model, &justpkg.ParseErrors{Items: p.errs}
}

func (p detailedParserStub) ParseFileDetailed(_ context.Context, _ io.Reader) (*justpkg.Justfile, []error) {
	return p.model, p.errs
}

func TestReadJustfileDetailed(t *testing.T) {
	tests := []struct {
		name         string
		useDetailed  bool
		parserErrs   []error
		wantErrs     int
		wantOpenFail bool
	}{
		{
			name:        "detailed parser returns accumulated errors",
			useDetailed: true,
			parserErrs: []error{
				justpkg.ParserError{Kind: justpkg.ParserErrorSyntax, Line: 1, Column: 1, Message: "invalid statement"},
				justpkg.ParserError{Kind: justpkg.ParserErrorStructural, Line: 2, Column: 1, Message: "missing recipe"},
			},
			wantErrs: 2,
		},
		{
			name:        "fallback parser returns single error",
			useDetailed: false,
			parserErrs: []error{
				justpkg.ParserError{Kind: justpkg.ParserErrorSyntax, Line: 1, Column: 1, Message: "invalid statement"},
			},
			wantErrs: 1,
		},
		{
			name:         "open failure is returned separately",
			wantOpenFail: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			filename := filepath.Join(t.TempDir(), "Justfile")
			if !tc.wantOpenFail {
				require.NoError(t, os.WriteFile(filename, []byte("task:\n    echo ok\n"), 0644))
			}

			var parser justpkg.Parser
			if tc.useDetailed {
				parser = detailedParserStub{model: justpkg.NewJustfile(), errs: tc.parserErrs}
			} else {
				parser = parserStub{model: justpkg.NewJustfile(), err: &justpkg.ParseErrors{Items: tc.parserErrs}}
			}

			model, errs, err := justpkg.ReadJustfileDetailed(ctx, filename, parser)
			if tc.wantOpenFail {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, model)
			assert.Len(t, errs, tc.wantErrs)
		})
	}
}
