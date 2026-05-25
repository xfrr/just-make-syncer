package makefile

import (
	"context"
	"strings"
)

type lineParser struct {
	tokens       []lineToken
	position     int
	makefile     *Makefile
	errs         []error
	lastRule     *Rule
	conditionals []*ConditionalBlock
}

func newLineParser(tokens []lineToken) *lineParser {
	return &lineParser{
		tokens:   tokens,
		makefile: NewMakefile(),
		errs:     []error{},
	}
}

func (p *lineParser) parse(ctx context.Context) (*Makefile, []error) {
	for p.position < len(p.tokens) {
		select {
		case <-ctx.Done():
			p.errs = append(p.errs, ctx.Err())
			return p.makefile, p.errs
		default:
		}

		token := p.tokens[p.position]
		switch token.Kind {
		case lineTokenBlank, lineTokenComment:
			p.lastRule = nil
		case lineTokenVariable:
			p.parseVariable(token)
			p.lastRule = nil
		case lineTokenRule:
			p.parseRule(token)
		case lineTokenRecipe:
			p.parseRecipe(token)
		case lineTokenDirective:
			p.parseDirective(token)
			p.lastRule = nil
		default:
			p.errs = append(p.errs, ParserError{
				Kind:    ParserErrorSyntax,
				Line:    token.StartLine,
				Column:  token.StartCol,
				Lexeme:  token.Trimmed,
				Message: "unsupported statement",
			})
			p.lastRule = nil
		}
		p.position++
	}

	for _, block := range p.conditionals {
		if block.End == nil {
			p.errs = append(p.errs, ParserError{
				Kind:    ParserErrorStructural,
				Line:    block.Start.Line,
				Column:  block.Start.Column,
				Lexeme:  string(block.Kind),
				Message: "conditional block was not closed with endif",
			})
		}
	}

	return p.makefile, p.errs
}

func (p *lineParser) parseVariable(token lineToken) {
	idx := strings.Index(token.Trimmed, token.Operator)
	if idx == -1 {
		p.errs = append(p.errs, ParserError{
			Kind:    ParserErrorSyntax,
			Line:    token.StartLine,
			Column:  token.StartCol,
			Lexeme:  token.Trimmed,
			Message: "invalid variable assignment",
		})
		return
	}

	name := strings.TrimSpace(token.Trimmed[:idx])
	valueRaw := strings.TrimSpace(token.Trimmed[idx+len(token.Operator):])
	variable := &Variable{
		Name:     name,
		Flavor:   AssignmentFlavor(token.Operator),
		Value:    parseExpression(valueRaw, token.StartLine, token.StartCol+idx+len(token.Operator)),
		Position: SourcePos{Line: token.StartLine, Column: token.StartCol},
	}
	p.makefile.Variables = append(p.makefile.Variables, variable)
	p.makefile.Vars[name] = valueRaw
	p.makefile.addStatement(Statement{Kind: StatementVariable, Variable: variable}, p.conditionals)
}

func (p *lineParser) parseRule(token lineToken) {
	head, tail, found := strings.Cut(token.Trimmed, ":")
	if !found {
		p.errs = append(p.errs, ParserError{
			Kind:    ParserErrorSyntax,
			Line:    token.StartLine,
			Column:  token.StartCol,
			Lexeme:  token.Trimmed,
			Message: "rule is missing ':' separator",
		})
		return
	}

	targets := compactStrings(strings.Fields(strings.TrimSpace(head)))
	if len(targets) == 0 {
		p.errs = append(p.errs, ParserError{
			Kind:    ParserErrorSyntax,
			Line:    token.StartLine,
			Column:  token.StartCol,
			Lexeme:  token.Trimmed,
			Message: "rule must declare at least one target",
		})
		return
	}

	prerequisiteParts := compactStrings(strings.Fields(strings.TrimSpace(tail)))
	prerequisites := make([]Expression, 0, len(prerequisiteParts))
	for _, part := range prerequisiteParts {
		prerequisites = append(prerequisites, parseExpression(part, token.StartLine, token.StartCol+len(head)+1))
	}

	rule := &Rule{
		Targets:       targets,
		Prerequisites: prerequisites,
		Recipes:       []string{},
		Position:      SourcePos{Line: token.StartLine, Column: token.StartCol},
	}
	p.makefile.Rules = append(p.makefile.Rules, rule)
	if len(prerequisites) > 0 {
		p.makefile.Commands[targets[0]] = ""
	}
	p.makefile.addStatement(Statement{Kind: StatementRule, Rule: rule}, p.conditionals)
	p.lastRule = rule
}

func (p *lineParser) parseRecipe(token lineToken) {
	if p.lastRule == nil {
		p.errs = append(p.errs, ParserError{
			Kind:    ParserErrorStructural,
			Line:    token.StartLine,
			Column:  1,
			Lexeme:  token.Raw,
			Message: "recipe line has no preceding rule",
		})
		return
	}

	recipe := strings.TrimPrefix(token.Raw, "\t")
	p.lastRule.Recipes = append(p.lastRule.Recipes, recipe)
	p.makefile.Commands[p.lastRule.Targets[0]] = strings.Join(p.lastRule.Recipes, "\n")
}

func (p *lineParser) parseDirective(token lineToken) {
	keyword, _ := matchDirectiveKeyword(token.Trimmed)
	arguments := strings.TrimSpace(strings.TrimPrefix(token.Trimmed, keyword))
	directive := &Directive{
		Kind:     DirectiveKind(keyword),
		Raw:      token.Trimmed,
		Position: SourcePos{Line: token.StartLine, Column: token.StartCol},
	}

	switch directive.Kind {
	case DirectiveInclude:
		for _, part := range compactStrings(strings.Fields(arguments)) {
			directive.Arguments = append(directive.Arguments, parseExpression(part, token.StartLine, token.StartCol+len(keyword)+1))
		}
		if len(directive.Arguments) == 0 {
			p.errs = append(p.errs, ParserError{
				Kind:    ParserErrorDirective,
				Line:    token.StartLine,
				Column:  token.StartCol,
				Lexeme:  token.Trimmed,
				Message: "include requires at least one path",
			})
		}
	case DirectiveIfEq, DirectiveIfNeq:
		args := parseConditionalArguments(arguments)
		if len(args) == 0 {
			p.errs = append(p.errs, ParserError{
				Kind:    ParserErrorDirective,
				Line:    token.StartLine,
				Column:  token.StartCol,
				Lexeme:  token.Trimmed,
				Message: "conditional directive requires arguments",
			})
		}
		for _, arg := range args {
			directive.Arguments = append(directive.Arguments, parseExpression(arg, token.StartLine, token.StartCol+len(keyword)+1))
		}
		block := &ConditionalBlock{
			Kind:      directive.Kind,
			Condition: directive.Arguments,
			Start:     directive.Position,
		}
		p.makefile.Conditionals = append(p.makefile.Conditionals, block)
		p.conditionals = append(p.conditionals, block)
	case DirectivePhony:
		phonyArgs := strings.TrimSpace(strings.TrimPrefix(arguments, ":"))
		for _, part := range compactStrings(strings.Fields(phonyArgs)) {
			directive.Arguments = append(directive.Arguments, parseExpression(part, token.StartLine, token.StartCol+len(keyword)+1))
		}
	case DirectiveElse:
		if len(p.conditionals) == 0 {
			p.errs = append(p.errs, ParserError{
				Kind:    ParserErrorDirective,
				Line:    token.StartLine,
				Column:  token.StartCol,
				Lexeme:  token.Trimmed,
				Message: "else without matching ifeq/ifneq",
			})
			break
		}
		current := p.conditionals[len(p.conditionals)-1]
		if current.ElseSeen {
			p.errs = append(p.errs, ParserError{
				Kind:    ParserErrorDirective,
				Line:    token.StartLine,
				Column:  token.StartCol,
				Lexeme:  token.Trimmed,
				Message: "conditional already has an else branch",
			})
			break
		}
		current.ElseSeen = true
		current.ActiveInElse = true
		current.Else = &SourcePos{Line: token.StartLine, Column: token.StartCol}
	case DirectiveEndIf:
		if len(p.conditionals) == 0 {
			p.errs = append(p.errs, ParserError{
				Kind:    ParserErrorDirective,
				Line:    token.StartLine,
				Column:  token.StartCol,
				Lexeme:  token.Trimmed,
				Message: "endif without matching ifeq/ifneq",
			})
			break
		}
		current := p.conditionals[len(p.conditionals)-1]
		current.End = &SourcePos{Line: token.StartLine, Column: token.StartCol}
		current.ActiveInElse = false
		p.conditionals = p.conditionals[:len(p.conditionals)-1]
	}

	p.makefile.Directives = append(p.makefile.Directives, directive)
	p.makefile.addStatement(Statement{Kind: StatementDirective, Directive: directive}, p.conditionals)
}

func parseConditionalArguments(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}

	if strings.HasPrefix(raw, "(") && strings.HasSuffix(raw, ")") {
		return splitTopLevel(strings.TrimSuffix(strings.TrimPrefix(raw, "("), ")"), ',')
	}

	return compactStrings(strings.Fields(raw))
}
