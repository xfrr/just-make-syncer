package makefile

import (
	"fmt"
	"sort"
	"strings"
)

type StatementKind string

const (
	StatementVariable  StatementKind = "variable"
	StatementRule      StatementKind = "rule"
	StatementDirective StatementKind = "directive"
)

type AssignmentFlavor string

const (
	AssignmentRecursive   AssignmentFlavor = "="
	AssignmentSimple      AssignmentFlavor = ":="
	AssignmentConditional AssignmentFlavor = "?="
	AssignmentAppend      AssignmentFlavor = "+="
)

type DirectiveKind string

const (
	DirectiveInclude DirectiveKind = "include"
	DirectivePhony   DirectiveKind = ".PHONY"
	DirectiveIfEq    DirectiveKind = "ifeq"
	DirectiveIfNeq   DirectiveKind = "ifneq"
	DirectiveElse    DirectiveKind = "else"
	DirectiveEndIf   DirectiveKind = "endif"
)

type SourcePos struct {
	Line   int
	Column int
}

type Expression struct {
	Raw          string
	VariableRefs []VariableRef
	Functions    []FunctionCall
}

type VariableRef struct {
	Name     string
	Raw      string
	Position SourcePos
}

type FunctionCall struct {
	Name     string
	Raw      string
	Args     []Expression
	Position SourcePos
}

type Variable struct {
	Name     string
	Flavor   AssignmentFlavor
	Value    Expression
	Position SourcePos
}

type Rule struct {
	Targets       []string
	Prerequisites []Expression
	Recipes       []string
	Comments      []string
	Position      SourcePos
}

type Directive struct {
	Kind      DirectiveKind
	Raw       string
	Arguments []Expression
	Position  SourcePos
}

type ConditionalBlock struct {
	Kind         DirectiveKind
	Condition    []Expression
	Start        SourcePos
	Else         *SourcePos
	End          *SourcePos
	ElseSeen     bool
	Statements   []Statement
	ElseBranch   []Statement
	ActiveInElse bool
}

type Statement struct {
	Kind      StatementKind
	Variable  *Variable
	Rule      *Rule
	Directive *Directive
}

type Makefile struct {
	Statements   []Statement
	Variables    []*Variable
	Rules        []*Rule
	Directives   []*Directive
	Conditionals []*ConditionalBlock

	// Backward-compatible flattened views used by the rest of the repository.
	Vars     map[string]string
	Commands map[string]string
}

func NewMakefile() *Makefile {
	return &Makefile{
		Statements:   []Statement{},
		Variables:    []*Variable{},
		Rules:        []*Rule{},
		Directives:   []*Directive{},
		Conditionals: []*ConditionalBlock{},
		Vars:         make(map[string]string),
		Commands:     make(map[string]string),
	}
}

func (m *Makefile) addStatement(stmt Statement, conditionalStack []*ConditionalBlock) {
	m.Statements = append(m.Statements, stmt)
	if len(conditionalStack) == 0 {
		return
	}

	current := conditionalStack[len(conditionalStack)-1]
	if current.ActiveInElse {
		current.ElseBranch = append(current.ElseBranch, stmt)
		return
	}
	current.Statements = append(current.Statements, stmt)
}

// String returns a normalized string representation of the Makefile model.
func (m *Makefile) String() string {
	var builder strings.Builder

	if len(m.Statements) == 0 {
		m.writeFallback(&builder)
		return builder.String()
	}

	for idx, stmt := range m.Statements {
		if idx > 0 {
			separator := "\n"
			prev := m.Statements[idx-1]
			if prev.Kind == StatementRule && stmt.Kind == StatementRule {
				separator = "\n\n"
			}
			builder.WriteString(separator)
		}

		switch stmt.Kind {
		case StatementVariable:
			builder.WriteString(stmt.Variable.String())
		case StatementRule:
			builder.WriteString(stmt.Rule.String())
		case StatementDirective:
			builder.WriteString(stmt.Directive.String())
		}
	}

	return builder.String()
}

func (m *Makefile) writeFallback(builder *strings.Builder) {
	if len(m.Variables) > 0 {
		for idx, variable := range m.Variables {
			if idx > 0 {
				builder.WriteString("\n")
			}
			builder.WriteString(variable.String())
		}
		if len(m.Rules) > 0 || len(m.Directives) > 0 {
			builder.WriteString("\n")
		}
	}

	if len(m.Directives) > 0 {
		for idx, directive := range m.Directives {
			if idx > 0 {
				builder.WriteString("\n")
			}
			builder.WriteString(directive.String())
		}
		if len(m.Rules) > 0 {
			builder.WriteString("\n")
		}
	}

	if len(m.Rules) > 0 {
		for idx, rule := range m.Rules {
			if idx > 0 {
				builder.WriteString("\n\n")
			}
			builder.WriteString(rule.String())
		}
		return
	}

	if len(m.Vars) > 0 {
		keys := make([]string, 0, len(m.Vars))
		for key := range m.Vars {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			if builder.Len() > 0 {
				builder.WriteString("\n")
			}
			fmt.Fprintf(builder, "%s = %s", key, m.Vars[key])
		}
	}

	if len(m.Commands) == 0 {
		return
	}

	keys := make([]string, 0, len(m.Commands))
	for key := range m.Commands {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		if builder.Len() > 0 {
			builder.WriteString("\n")
		}
		fmt.Fprintf(builder, "%s:\n\t%s", key, m.Commands[key])
	}
}

func (v *Variable) String() string {
	return fmt.Sprintf("%s %s %s", v.Name, v.Flavor, strings.TrimSpace(v.Value.Raw))
}

func (r *Rule) String() string {
	var builder strings.Builder
	for _, comment := range r.Comments {
		builder.WriteString(comment)
		builder.WriteString("\n")
	}
	prereqs := make([]string, 0, len(r.Prerequisites))
	for _, expr := range r.Prerequisites {
		prereqs = append(prereqs, expr.Raw)
	}
	builder.WriteString(strings.Join(r.Targets, " "))
	builder.WriteString(":")
	if len(prereqs) > 0 {
		builder.WriteString(" ")
		builder.WriteString(strings.Join(prereqs, " "))
	}
	for _, recipe := range r.Recipes {
		builder.WriteString("\n\t")
		builder.WriteString(recipe)
	}
	return builder.String()
}

func (d *Directive) String() string {
	if d.Kind == DirectivePhony {
		if len(d.Arguments) == 0 {
			return string(DirectivePhony) + ":"
		}

		parts := make([]string, 0, len(d.Arguments))
		for _, arg := range d.Arguments {
			parts = append(parts, arg.Raw)
		}

		return fmt.Sprintf("%s: %s", DirectivePhony, strings.Join(parts, " "))
	}

	if len(d.Arguments) == 0 {
		return string(d.Kind)
	}

	parts := make([]string, 0, len(d.Arguments))
	for _, arg := range d.Arguments {
		parts = append(parts, arg.Raw)
	}

	return fmt.Sprintf("%s %s", d.Kind, strings.Join(parts, ", "))
}
