package git

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const (
	// DefaultHookName is the git hook that runs before each commit.
	DefaultHookName = "pre-commit"
)

// hookScript is the shell script written to the git hook file.
// It runs just-make-syncer sync and stages the Makefile so the updated
// version is included in the commit.
const hookScript = `#!/bin/sh
set -e

just-make-syncer sync
git add Makefile
`

// InstallHookOptions controls the behaviour of InstallHook.
type InstallHookOptions struct {
	// HookName is the git lifecycle hook to install (e.g. "pre-commit").
	HookName string
	// Force overwrites an existing hook file without error.
	Force bool
}

// InstallHook locates the .git/hooks directory starting from dir and writes
// a hook script that automatically synchronises the Justfile to the Makefile.
// dir is typically the working directory of the process.
func InstallHook(dir string, opts InstallHookOptions) error {
	if opts.HookName == "" {
		opts.HookName = DefaultHookName
	}

	gitDir, err := findGitDir(dir)
	if err != nil {
		return fmt.Errorf("could not locate .git directory: %w", err)
	}

	hooksDir := filepath.Join(gitDir, "hooks")
	if err := os.MkdirAll(hooksDir, 0o755); err != nil {
		return fmt.Errorf("failed to create hooks directory: %w", err)
	}

	hookPath := filepath.Join(hooksDir, opts.HookName)

	if !opts.Force {
		if _, err := os.Stat(hookPath); err == nil {
			return fmt.Errorf("hook already exists at %s (use --force to overwrite)", hookPath)
		}
	}

	if err := os.WriteFile(hookPath, []byte(hookScript), 0o755); err != nil {
		return fmt.Errorf("failed to write hook file: %w", err)
	}

	return nil
}

// findGitDir walks up from dir until it finds a directory that contains a
// .git entry, then returns the path to that .git entry.
func findGitDir(dir string) (string, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}

	for {
		candidate := filepath.Join(dir, ".git")
		info, err := os.Stat(candidate)
		if err == nil {
			if info.IsDir() {
				return candidate, nil
			}
			// .git can be a file in worktrees; not supported here.
			return "", errors.New(".git is not a directory (worktrees are not supported)")
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			// Reached the filesystem root without finding .git.
			break
		}
		dir = parent
	}

	return "", errors.New("no git repository found in current directory or any parent")
}
