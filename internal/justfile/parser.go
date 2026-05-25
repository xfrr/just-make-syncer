package justfile

import (
	"context"
	"io"
	"strings"
)

type Parser interface {
	ParseFile(ctx context.Context, r io.Reader) (*Justfile, error)
}

type DetailedParser interface {
	ParseFileDetailed(ctx context.Context, r io.Reader) (*Justfile, []error)
}

func NewDefaultParser() Parser {
	return &defaultParser{lexer: newLexer()}
}

func ParseReader(ctx context.Context, r io.Reader) (*Justfile, []error) {
	return (&defaultParser{lexer: newLexer()}).ParseFileDetailed(ctx, r)
}

func ParseString(ctx context.Context, input string) (*Justfile, []error) {
	return ParseReader(ctx, strings.NewReader(input))
}

type defaultParser struct {
	lexer *lexer
}

func (p *defaultParser) ParseFile(ctx context.Context, r io.Reader) (*Justfile, error) {
	justfile, errs := p.ParseFileDetailed(ctx, r)
	return justfile, combineErrors(errs)
}

func (p *defaultParser) ParseFileDetailed(ctx context.Context, r io.Reader) (*Justfile, []error) {
	lineTokens, lexErrs := p.lexer.Tokenize(ctx, r)
	parser := newLineParser(lineTokens)
	justfile, parseErrs := parser.parse(ctx)
	return justfile, append(lexErrs, parseErrs...)
}
