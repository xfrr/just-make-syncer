package makefile

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

type ParserErrorKind string

const (
	ParserErrorLexical    ParserErrorKind = "lexical"
	ParserErrorSyntax     ParserErrorKind = "syntax"
	ParserErrorDirective  ParserErrorKind = "directive"
	ParserErrorSemantic   ParserErrorKind = "semantic"
	ParserErrorStructural ParserErrorKind = "structural"
)

type ParserError struct {
	Kind    ParserErrorKind
	Line    int
	Column  int
	Lexeme  string
	Message string
}

func (e ParserError) Error() string {
	location := fmt.Sprintf("line %d", e.Line)
	if e.Column > 0 {
		location = fmt.Sprintf("%s, column %d", location, e.Column)
	}
	if e.Lexeme == "" {
		return fmt.Sprintf("%s error at %s: %s", e.Kind, location, e.Message)
	}
	return fmt.Sprintf("%s error at %s near %q: %s", e.Kind, location, e.Lexeme, e.Message)
}

type ParseErrors struct {
	Items []error
}

func (e *ParseErrors) Error() string {
	if e == nil || len(e.Items) == 0 {
		return ""
	}

	parts := make([]string, 0, len(e.Items))
	for _, item := range e.Items {
		parts = append(parts, item.Error())
	}
	return strings.Join(parts, "; ")
}

func (e *ParseErrors) Unwrap() []error {
	if e == nil {
		return nil
	}
	return e.Items
}

func IsNotExistError(err error) bool {
	var pathErr *os.PathError
	if errors.As(err, &pathErr) {
		return os.IsNotExist(pathErr)
	}
	return false
}

func combineErrors(errs []error) error {
	if len(errs) == 0 {
		return nil
	}
	return &ParseErrors{Items: errs}
}
