package makefile

import (
	"fmt"
	"os"
)

// WriteMakefile writes the Makefile model back to disk at the specified filename.
func WriteMakefile(filename string, makefile *Makefile) error {
	err := os.WriteFile(filename, []byte(makefile.String()), 0644)
	if err != nil {
		return fmt.Errorf("failed to write makefile: %w", err)
	}
	return nil
}
