package filesync

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/xfrr/just-make-sync/internal/justfile"
	"github.com/xfrr/just-make-sync/internal/makefile"
)

func SyncJustToMake(ctx context.Context, justfilePath, makefilePath string) error {
	justfileParser := justfile.NewDefaultParser()
	makefileParser := makefile.NewDefaultParser()

	justfile, justParseErrs, err := justfile.ReadJustfileDetailed(ctx, justfilePath, justfileParser)
	if err != nil {
		return err
	}
	if len(justParseErrs) > 0 {
		return fmt.Errorf("failed to parse justfile: %w", errors.Join(justParseErrs...))
	}

	mkf, err := makefile.ReadMakefile(ctx, makefilePath, makefileParser)
	if err != nil {
		// If the Makefile doesn't exist, we can start with an empty model
		if !makefile.IsNotExistError(err) {
			return err
		}
		mkf = makefile.NewMakefile() // Start with an empty Makefile model
	}

	// Compare justfile and makefile models, and apply necessary updates to makefile
	err = syncModels(justfile, mkf)
	if err != nil {
		return err
	}

	// Write updated makefile back to disk
	err = makefile.WriteMakefile(makefilePath, mkf)
	if err != nil {
		return err
	}
	return nil
}

func syncModels(jtf *justfile.Justfile, mkf *makefile.Makefile) error {
	if jtf == nil {
		return errors.New("justfile model is nil")
	}
	if mkf == nil {
		return errors.New("makefile model is nil")
	}

	mkf.Statements = []makefile.Statement{}
	mkf.Variables = []*makefile.Variable{}
	mkf.Rules = []*makefile.Rule{}
	mkf.Directives = []*makefile.Directive{}
	mkf.Conditionals = []*makefile.ConditionalBlock{}
	mkf.Vars = map[string]string{}
	mkf.Commands = map[string]string{}

	varNames := sortedKeys(jtf.Vars)
	for _, name := range varNames {
		value := jtf.Vars[name]
		variable := &makefile.Variable{
			Name:   name,
			Flavor: makefile.AssignmentRecursive,
			Value: makefile.Expression{
				Raw: value,
			},
		}

		mkf.Vars[name] = value
		mkf.Variables = append(mkf.Variables, variable)
		mkf.Statements = append(mkf.Statements, makefile.Statement{
			Kind:     makefile.StatementVariable,
			Variable: variable,
		})
	}

	targetSet := map[string]struct{}{}
	for target := range jtf.Commands {
		targetSet[target] = struct{}{}
	}
	for target := range jtf.Dependencies {
		targetSet[target] = struct{}{}
	}

	targets := []string{}
	for target := range targetSet {
		targets = append(targets, target)
	}
	sort.Strings(targets)

	phonyTargets := []string{}

	for _, target := range targets {
		deps := jtf.Dependencies[target]
		prerequisites := []makefile.Expression{}
		for _, dep := range deps {
			prerequisites = append(prerequisites, makefile.Expression{Raw: dep})
		}

		recipes := []string{}
		commandBody := jtf.Commands[target]
		if commandBody != "" {
			phonyTargets = append(phonyTargets, target)
			for line := range strings.SplitSeq(commandBody, "\n") {
				if strings.TrimSpace(line) == "" {
					continue
				}
				recipes = append(recipes, line)
			}
		}

		rule := &makefile.Rule{
			Targets:       []string{target},
			Prerequisites: prerequisites,
			Recipes:       recipes,
			Comments:      append([]string{}, jtf.Comments[target]...),
		}

		mkf.Rules = append(mkf.Rules, rule)
		mkf.Commands[target] = strings.Join(recipes, "\n")
		mkf.Statements = append(mkf.Statements, makefile.Statement{
			Kind: makefile.StatementRule,
			Rule: rule,
		})
	}

	if len(phonyTargets) > 0 {
		sort.Strings(phonyTargets)
		phonyArguments := []makefile.Expression{}
		for _, target := range phonyTargets {
			phonyArguments = append(phonyArguments, makefile.Expression{Raw: target})
		}

		directive := &makefile.Directive{
			Kind:      makefile.DirectivePhony,
			Arguments: phonyArguments,
		}
		mkf.Directives = append(mkf.Directives, directive)
		mkf.Statements = append([]makefile.Statement{{
			Kind:      makefile.StatementDirective,
			Directive: directive,
		}}, mkf.Statements...)
	}

	return nil
}

func sortedKeys(values map[string]string) []string {
	keys := []string{}
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
