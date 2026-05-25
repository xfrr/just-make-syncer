package justfile

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"strings"
)

type lineTokenKind string

const (
	lineTokenBlank      lineTokenKind = "blank"
	lineTokenComment    lineTokenKind = "comment"
	lineTokenVariable   lineTokenKind = "variable"
	lineTokenImport     lineTokenKind = "import"
	lineTokenRecipeHead lineTokenKind = "recipe-head"
	lineTokenRecipeBody lineTokenKind = "recipe-body"
	lineTokenUnknown    lineTokenKind = "unknown"
)

type lineToken struct {
	Kind     lineTokenKind
	Raw      string
	Trimmed  string
	Line     int
	Column   int
	Operator string
	Name     string
}

type lexer struct{}

func newLexer() *lexer {
	return &lexer{}
}

func (l *lexer) Tokenize(ctx context.Context, r io.Reader) ([]lineToken, []error) {
	scanner := bufio.NewScanner(r)
	line := 0
	tokens := []lineToken{}
	errs := []error{}

	for scanner.Scan() {
		select {
		case <-ctx.Done():
			return tokens, append(errs, ctx.Err())
		default:
		}

		line++
		raw := scanner.Text()
		token, err := classifyLine(raw, line)
		if err != nil {
			errs = append(errs, err)
		}
		tokens = append(tokens, token)
	}

	if err := scanner.Err(); err != nil {
		errs = append(errs, fmt.Errorf("read justfile: %w", err))
	}

	return tokens, errs
}

func classifyLine(raw string, line int) (lineToken, error) {
	trimmed := strings.TrimSpace(raw)
	token := lineToken{
		Kind:    lineTokenUnknown,
		Raw:     raw,
		Trimmed: trimmed,
		Line:    line,
		Column:  firstContentColumn(raw),
	}

	if trimmed == "" {
		token.Kind = lineTokenBlank
		return token, nil
	}
	if strings.HasPrefix(trimmed, "#") {
		token.Kind = lineTokenComment
		return token, nil
	}
	if startsIndented(raw) {
		token.Kind = lineTokenRecipeBody
		return token, nil
	}
	if strings.HasPrefix(trimmed, "import ") {
		token.Kind = lineTokenImport
		return token, nil
	}
	if name, op, ok := detectAssignment(trimmed); ok {
		token.Kind = lineTokenVariable
		token.Name = name
		token.Operator = op
		return token, nil
	}
	if looksRecipeHeader(trimmed) {
		token.Kind = lineTokenRecipeHead
		name, _, _ := strings.Cut(trimmed, ":")
		token.Name = strings.TrimSpace(name)
		return token, nil
	}

	return token, ParserError{
		Kind:    ParserErrorLexical,
		Line:    line,
		Column:  token.Column,
		Lexeme:  trimmed,
		Message: "could not classify line",
	}
}

func startsIndented(raw string) bool {
	if raw == "" {
		return false
	}
	return raw[0] == ' ' || raw[0] == '\t'
}

func firstContentColumn(raw string) int {
	for idx, r := range raw {
		if r != ' ' && r != '\t' {
			return idx + 1
		}
	}
	return 1
}

func detectAssignment(trimmed string) (string, string, bool) {
	operators := []string{":=", "?=", "="}
	bestIdx := -1
	bestOp := ""
	for _, op := range operators {
		idx := strings.Index(trimmed, op)
		if idx == -1 {
			continue
		}
		if strings.Contains(trimmed[:idx], ":") {
			continue
		}
		if bestIdx == -1 || idx < bestIdx {
			bestIdx = idx
			bestOp = op
		}
	}
	if bestIdx == -1 {
		return "", "", false
	}
	name := strings.TrimSpace(trimmed[:bestIdx])
	if name == "" {
		return "", "", false
	}
	return name, bestOp, true
}

func looksRecipeHeader(trimmed string) bool {
	idx := strings.Index(trimmed, ":")
	if idx <= 0 {
		return false
	}
	name := strings.TrimSpace(trimmed[:idx])
	if strings.Contains(name, " ") || strings.Contains(name, "=") {
		return false
	}
	return true
}
