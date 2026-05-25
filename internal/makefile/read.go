package makefile

import (
	"context"
	"errors"
	"fmt"
	"os"
)

func ReadMakefile(ctx context.Context, filename string, parser Parser) (*Makefile, error) {
	makefile, errs, err := ReadMakefileDetailed(ctx, filename, parser)
	if err != nil {
		return nil, err
	}
	if len(errs) > 0 {
		return makefile, combineErrors(errs)
	}
	return makefile, nil
}

func ReadMakefileDetailed(ctx context.Context, filename string, parser Parser) (*Makefile, []error, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to open makefile: %w", err)
	}
	defer file.Close()

	if detailedParser, ok := parser.(DetailedParser); ok {
		makefile, errs := detailedParser.ParseFileDetailed(ctx, file)
		return makefile, errs, nil
	}

	makefile, parseErr := parser.ParseFile(ctx, file)
	if parseErr != nil {
		aggregated := &ParseErrors{}
		if errors.As(parseErr, &aggregated) {
			return makefile, aggregated.Items, nil
		}
		return makefile, []error{parseErr}, nil
	}
	return makefile, nil, nil
}
