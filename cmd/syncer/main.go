package main

import (
	"github.com/spf13/cobra"
	"github.com/xfrr/just-make-sync/internal/filesync"
	"github.com/xfrr/just-make-sync/internal/git"
)

func main() {
	rootCmd := cobra.Command{
		Use:   "just-make-syncer",
		Short: "A tool to synchronize Justfiles and Makefiles",
	}

	rootCmd.AddCommand(&filesync.NewSyncCmd().Command)
	rootCmd.AddCommand(&git.NewInstallHookCmd().Command)

	if err := rootCmd.Execute(); err != nil {
		panic(err)
	}
}
