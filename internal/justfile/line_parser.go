package justfile

import (
	"context"
	"strings"
)

type lineParser struct {
	tokens          []lineToken
	position        int
	justfile        *Justfile
	errs            []error
	currentCommand  string
	pendingComments []string
}

func newLineParser(tokens []lineToken) *lineParser {
	return &lineParser{
		tokens:   tokens,
		justfile: NewJustfile(),
		errs:     []error{},
	}
}

func (p *lineParser) parse(ctx context.Context) (*Justfile, []error) {
	for p.position < len(p.tokens) {
		select {
		case <-ctx.Done():
			p.errs = append(p.errs, ctx.Err())
			return p.justfile, p.errs
		default:
		}

		token := p.tokens[p.position]
		switch token.Kind {
		case lineTokenBlank:
			p.pendingComments = nil
			p.currentCommand = ""
		case lineTokenComment:
			p.pendingComments = append(p.pendingComments, token.Trimmed)
			p.currentCommand = ""
		case lineTokenVariable:
			p.parseVariable(token)
			p.pendingComments = nil
			p.currentCommand = ""
		case lineTokenImport:
			p.parseImport(token)
			p.pendingComments = nil
			p.currentCommand = ""
		case lineTokenRecipeHead:
			p.parseRecipeHeader(token)
		case lineTokenRecipeBody:
			p.parseRecipeBody(token)
		case lineTokenUnknown:
			p.errs = append(p.errs, ParserError{
				Kind:    ParserErrorSyntax,
				Line:    token.Line,
				Column:  token.Column,
				Lexeme:  token.Trimmed,
				Message: "unsupported statement",
			})
			p.pendingComments = nil
			p.currentCommand = ""
		}
		p.position++
	}

	return p.justfile, p.errs
}

func (p *lineParser) parseVariable(token lineToken) {
	idx := strings.Index(token.Trimmed, token.Operator)
	if idx == -1 {
		p.errs = append(p.errs, ParserError{
			Kind:    ParserErrorSyntax,
			Line:    token.Line,
			Column:  token.Column,
			Lexeme:  token.Trimmed,
			Message: "invalid variable assignment",
		})
		return
	}

	name := strings.TrimSpace(token.Trimmed[:idx])
	value := strings.TrimSpace(token.Trimmed[idx+len(token.Operator):])
	if name == "" {
		p.errs = append(p.errs, ParserError{
			Kind:    ParserErrorSyntax,
			Line:    token.Line,
			Column:  token.Column,
			Lexeme:  token.Trimmed,
			Message: "variable name is required",
		})
		return
	}
	p.justfile.Vars[name] = value
}

func (p *lineParser) parseImport(token lineToken) {
	raw := strings.TrimSpace(strings.TrimPrefix(token.Trimmed, "import"))
	if raw == "" {
		p.errs = append(p.errs, ParserError{
			Kind:    ParserErrorSyntax,
			Line:    token.Line,
			Column:  token.Column,
			Lexeme:  token.Trimmed,
			Message: "import requires a path",
		})
		return
	}

	parts := strings.FieldsSeq(raw)
	for part := range parts {
		p.justfile.Imports = append(p.justfile.Imports, strings.Trim(part, "\"'"))
	}
}

func (p *lineParser) parseRecipeHeader(token lineToken) {
	head, tail, found := strings.Cut(token.Trimmed, ":")
	if !found {
		p.errs = append(p.errs, ParserError{
			Kind:    ParserErrorSyntax,
			Line:    token.Line,
			Column:  token.Column,
			Lexeme:  token.Trimmed,
			Message: "recipe header must include ':'",
		})
		p.currentCommand = ""
		return
	}

	name := strings.TrimSpace(head)
	if name == "" {
		p.errs = append(p.errs, ParserError{
			Kind:    ParserErrorSyntax,
			Line:    token.Line,
			Column:  token.Column,
			Lexeme:  token.Trimmed,
			Message: "recipe name is required",
		})
		p.currentCommand = ""
		return
	}

	depsRaw := stripInlineComment(strings.TrimSpace(tail))
	deps := []string{}
	if depsRaw != "" {
		deps = strings.Fields(depsRaw)
	}

	p.justfile.Dependencies[name] = deps
	if _, ok := p.justfile.Commands[name]; !ok {
		p.justfile.Commands[name] = ""
	}
	if len(p.pendingComments) > 0 {
		p.justfile.Comments[name] = append([]string{}, p.pendingComments...)
	}
	p.pendingComments = nil
	p.currentCommand = name
}

func (p *lineParser) parseRecipeBody(token lineToken) {
	if p.currentCommand == "" {
		p.errs = append(p.errs, ParserError{
			Kind:    ParserErrorStructural,
			Line:    token.Line,
			Column:  token.Column,
			Lexeme:  token.Raw,
			Message: "recipe command has no preceding recipe header",
		})
		return
	}

	line := strings.TrimLeft(token.Raw, " \t")
	if line == "" {
		return
	}
	current := p.justfile.Commands[p.currentCommand]
	if current == "" {
		p.justfile.Commands[p.currentCommand] = line
		return
	}
	p.justfile.Commands[p.currentCommand] = current + "\n" + line
}

func stripInlineComment(raw string) string {
	before, _, ok := strings.Cut(raw, "#")
	if !ok {
		return raw
	}
	return strings.TrimSpace(before)
}
