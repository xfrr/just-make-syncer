package git

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// InstallHookCmd is the Cobra command that installs the git hook.
type InstallHookCmd struct {
	cobra.Command

	hookName string
	force    bool
}

// NewInstallHookCmd constructs and returns the install-hook command.
func NewInstallHookCmd() *InstallHookCmd {
	cmd := &InstallHookCmd{}
	cmd.Use = "install-hook"
	cmd.Short = "Install a git hook to automatically sync the Justfile on commit"
	cmd.Long = `Installs a git hook in the nearest .git/hooks directory.

The hook runs "just-make-syncer sync" before each commit so that the Makefile
is always kept in sync with the Justfile.  The updated Makefile is then staged
automatically so it is included in the commit.`

	cmd.Flags().StringVar(
		&cmd.hookName, "hook", DefaultHookName,
		`Git hook name to install (e.g. pre-commit, post-commit)`,
	)
	cmd.Flags().BoolVar(
		&cmd.force, "force", false,
		"Overwrite an existing hook file",
	)

	cmd.RunE = cmd.run
	return cmd
}

func (c *InstallHookCmd) run(cmd *cobra.Command, _ []string) error {
	dir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("failed to get working directory: %w", err)
	}

	opts := InstallHookOptions{
		HookName: c.hookName,
		Force:    c.force,
	}

	if err := InstallHook(dir, opts); err != nil {
		return err
	}

	cmd.Printf("Hook %q installed successfully.\n", c.hookName)
	return nil
}
