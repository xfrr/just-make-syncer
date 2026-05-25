package makefile

import "strings"

func parseExpression(raw string, line, column int) Expression {
	expr := Expression{Raw: strings.TrimSpace(raw)}
	parseReferences(expr.Raw, line, column, &expr)
	return expr
}

func parseReferences(raw string, line, column int, expr *Expression) {
	for idx := 0; idx < len(raw); idx++ {
		if raw[idx] != '$' || idx+1 >= len(raw) {
			continue
		}

		open := raw[idx+1]
		if open != '(' && open != '{' {
			continue
		}

		closingDelimiter := byte(')')
		if open == '{' {
			closingDelimiter = '}'
		}

		content, end, ok := readBalanced(raw, idx+2, open, closingDelimiter)
		if !ok {
			return
		}

		position := SourcePos{Line: line, Column: column + idx}
		rawRef := raw[idx : end+1]
		trimmedContent := strings.TrimSpace(content)
		name, args, isFunc := parseFunctionSignature(trimmedContent)
		if isFunc {
			call := FunctionCall{Name: name, Raw: rawRef, Position: position}
			for _, arg := range args {
				call.Args = append(call.Args, parseExpression(arg, line, column+idx))
			}
			expr.Functions = append(expr.Functions, call)
		} else {
			expr.VariableRefs = append(expr.VariableRefs, VariableRef{Name: trimmedContent, Raw: rawRef, Position: position})
		}

		idx = end
	}
}

func readBalanced(raw string, start int, open, closeDelimiter byte) (string, int, bool) {
	depth := 1
	for idx := start; idx < len(raw); idx++ {
		switch raw[idx] {
		case open:
			depth++
		case closeDelimiter:
			depth--
			if depth == 0 {
				return raw[start:idx], idx, true
			}
		}
	}
	return "", len(raw) - 1, false
}

func parseFunctionSignature(content string) (string, []string, bool) {
	if content == "" {
		return "", nil, false
	}

	knownFunctions := map[string]struct{}{
		"wildcard":   {},
		"shell":      {},
		"patsubst":   {},
		"subst":      {},
		"call":       {},
		"strip":      {},
		"findstring": {},
	}

	nameEnd := strings.IndexAny(content, " \t,")
	if nameEnd == -1 {
		return "", nil, false
	}

	name := strings.TrimSpace(content[:nameEnd])
	if _, ok := knownFunctions[name]; !ok {
		return "", nil, false
	}

	rest := strings.TrimSpace(content[nameEnd:])
	if rest == "" {
		return name, nil, true
	}

	return name, splitTopLevel(rest, ','), true
}

func splitTopLevel(raw string, separator rune) []string {
	parts := []string{}
	depth := 0
	start := 0
	for idx, r := range raw {
		switch r {
		case '(', '{':
			depth++
		case ')', '}':
			if depth > 0 {
				depth--
			}
		case separator:
			if depth == 0 {
				parts = append(parts, strings.TrimSpace(raw[start:idx]))
				start = idx + 1
			}
		}
	}
	parts = append(parts, strings.TrimSpace(raw[start:]))
	return compactStrings(parts)
}

func compactStrings(parts []string) []string {
	filtered := parts[:0]
	for _, part := range parts {
		if part == "" {
			continue
		}
		filtered = append(filtered, part)
	}
	return filtered
}
