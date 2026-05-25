package makefile

import (
	"context"
	"io"
	"strings"
)

type Parser interface {
	ParseFile(ctx context.Context, r io.Reader) (*Makefile, error)
}

type DetailedParser interface {
	ParseFileDetailed(ctx context.Context, r io.Reader) (*Makefile, []error)
}

type defaultParser struct {
	lexer *lexer
}

func NewDefaultParser() Parser {
	return &defaultParser{lexer: newLexer()}
}

func ParseReader(ctx context.Context, r io.Reader) (*Makefile, []error) {
	return (&defaultParser{lexer: newLexer()}).ParseFileDetailed(ctx, r)
}

func ParseString(ctx context.Context, input string) (*Makefile, []error) {
	return ParseReader(ctx, strings.NewReader(input))
}

func (p *defaultParser) ParseFile(ctx context.Context, r io.Reader) (*Makefile, error) {
	makefile, errs := p.ParseFileDetailed(ctx, r)
	return makefile, combineErrors(errs)
}

func (p *defaultParser) ParseFileDetailed(ctx context.Context, r io.Reader) (*Makefile, []error) {
	lineTokens, lexErrs := p.lexer.Tokenize(ctx, r)
	parser := newLineParser(lineTokens)
	makefile, parseErrs := parser.parse(ctx)
	return makefile, append(lexErrs, parseErrs...)
}
