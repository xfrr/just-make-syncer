package makefile

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"strings"
)

type lineTokenKind string

const (
	lineTokenBlank     lineTokenKind = "blank"
	lineTokenComment   lineTokenKind = "comment"
	lineTokenVariable  lineTokenKind = "variable"
	lineTokenRule      lineTokenKind = "rule"
	lineTokenRecipe    lineTokenKind = "recipe"
	lineTokenDirective lineTokenKind = "directive"
	lineTokenUnknown   lineTokenKind = "unknown"
)

type lineToken struct {
	Kind       lineTokenKind
	Raw        string
	Trimmed    string
	StartLine  int
	EndLine    int
	StartCol   int
	Operator   string
	Identifier string
}

type lexer struct{}

func newLexer() *lexer {
	return &lexer{}
}

func (l *lexer) Tokenize(ctx context.Context, r io.Reader) ([]lineToken, []error) {
	reader := bufio.NewReader(r)
	physicalLines := []string{}

	for {
		select {
		case <-ctx.Done():
			return nil, []error{ctx.Err()}
		default:
		}

		line, err := reader.ReadString('\n')
		if err != nil && err != io.EOF {
			return nil, []error{fmt.Errorf("read makefile: %w", err)}
		}

		line = strings.TrimSuffix(line, "\n")
		line = strings.TrimSuffix(line, "\r")
		physicalLines = append(physicalLines, line)

		if err == io.EOF {
			break
		}
	}

	logicalLines := collapseContinuations(physicalLines)
	tokens := make([]lineToken, 0, len(logicalLines))
	errs := []error{}

	for _, logicalLine := range logicalLines {
		select {
		case <-ctx.Done():
			return tokens, append(errs, ctx.Err())
		default:
		}

		token, err := classifyLine(logicalLine)
		if err != nil {
			errs = append(errs, err)
		}
		tokens = append(tokens, token)
	}

	return tokens, errs
}

type logicalLine struct {
	raw       string
	startLine int
	endLine   int
}

func collapseContinuations(lines []string) []logicalLine {
	logicalLines := make([]logicalLine, 0, len(lines))
	if len(lines) == 0 {
		return logicalLines
	}

	var current strings.Builder
	startLine := 1
	inContinuation := false

	flush := func(endLine int) {
		logicalLines = append(logicalLines, logicalLine{
			raw:       current.String(),
			startLine: startLine,
			endLine:   endLine,
		})
		current.Reset()
		inContinuation = false
	}

	for idx, line := range lines {
		lineNumber := idx + 1
		if !inContinuation {
			startLine = lineNumber
		}

		trimmed := strings.TrimRight(line, " \t")
		isRecipe := strings.HasPrefix(line, "\t")
		if current.Len() > 0 {
			current.WriteString(" ")
		}
		if strings.HasSuffix(trimmed, "\\") && !isRecipe {
			current.WriteString(strings.TrimSuffix(trimmed, "\\"))
			inContinuation = true
			continue
		}

		current.WriteString(line)
		flush(lineNumber)
	}

	if current.Len() > 0 {
		flush(len(lines))
	}

	return logicalLines
}

func classifyLine(line logicalLine) (lineToken, error) {
	raw := line.raw
	trimmed := strings.TrimSpace(raw)
	token := lineToken{
		Kind:      lineTokenUnknown,
		Raw:       raw,
		Trimmed:   trimmed,
		StartLine: line.startLine,
		EndLine:   line.endLine,
		StartCol:  firstContentColumn(raw),
	}

	if trimmed == "" {
		token.Kind = lineTokenBlank
		return token, nil
	}

	if strings.HasPrefix(trimmed, "#") {
		token.Kind = lineTokenComment
		return token, nil
	}

	if strings.HasPrefix(raw, "\t") {
		token.Kind = lineTokenRecipe
		return token, nil
	}

	if keyword, ok := matchDirectiveKeyword(trimmed); ok {
		token.Kind = lineTokenDirective
		token.Identifier = keyword
		return token, nil
	}

	if name, op, ok := detectAssignment(trimmed); ok {
		token.Kind = lineTokenVariable
		token.Identifier = name
		token.Operator = op
		return token, nil
	}

	if strings.Contains(trimmed, ":") {
		token.Kind = lineTokenRule
		return token, nil
	}

	return token, ParserError{
		Kind:    ParserErrorLexical,
		Line:    line.startLine,
		Column:  firstContentColumn(raw),
		Lexeme:  trimmed,
		Message: "could not classify line",
	}
}

func firstContentColumn(raw string) int {
	for idx, r := range raw {
		if r != ' ' && r != '\t' {
			return idx + 1
		}
	}
	return 1
}

func matchDirectiveKeyword(trimmed string) (string, bool) {
	if strings.HasPrefix(trimmed, ".PHONY") {
		if trimmed == ".PHONY" || trimmed == ".PHONY:" || strings.HasPrefix(trimmed, ".PHONY:") {
			return ".PHONY", true
		}
	}

	for _, keyword := range []string{"ifeq", "ifneq", "else", "endif", "include"} {
		if trimmed == keyword || strings.HasPrefix(trimmed, keyword+" ") {
			return keyword, true
		}
	}
	return "", false
}

func detectAssignment(trimmed string) (string, string, bool) {
	operators := []string{":=", "?=", "+=", "="}
	bestIdx := -1
	bestOp := ""
	for _, op := range operators {
		idx := strings.Index(trimmed, op)
		if idx == -1 {
			continue
		}
		if colon := strings.Index(trimmed, ":"); colon >= 0 && colon < idx && op != ":=" {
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
