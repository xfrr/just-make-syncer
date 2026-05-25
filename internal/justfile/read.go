package justfile

import (
	"context"
	"errors"
	"fmt"
	"os"
)

func ReadJustfile(ctx context.Context, filename string, parser Parser) (*Justfile, error) {
	justfile, errs, err := ReadJustfileDetailed(ctx, filename, parser)
	if err != nil {
		return nil, err
	}
	if len(errs) > 0 {
		return justfile, combineErrors(errs)
	}
	return justfile, nil
}

func ReadJustfileDetailed(ctx context.Context, filename string, parser Parser) (*Justfile, []error, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to open justfile: %w", err)
	}
	defer file.Close()

	if detailedParser, ok := parser.(DetailedParser); ok {
		justfile, errs := detailedParser.ParseFileDetailed(ctx, file)
		return justfile, errs, nil
	}

	justfile, parseErr := parser.ParseFile(ctx, file)
	if parseErr != nil {
		aggregated := &ParseErrors{}
		if errors.As(parseErr, &aggregated) {
			return justfile, aggregated.Items, nil
		}
		return justfile, []error{parseErr}, nil
	}

	return justfile, nil, nil
}
