package filesync

import (
	"github.com/spf13/cobra"
)

type SyncCmd struct {
	cobra.Command

	justfilePath string
	makefilePath string
}

func NewSyncCmd() *SyncCmd {
	cmd := &SyncCmd{}
	cmd.Use = "sync"
	cmd.Short = "Synchronize files between source and destination"
	cmd.Flags().StringVarP(
		&cmd.justfilePath,
		"justfile",
		"j",
		"Justfile",
		"Path to the source Justfile",
	)
	cmd.Flags().StringVarP(
		&cmd.makefilePath,
		"makefile",
		"m",
		"Makefile",
		"Path to the destination Makefile",
	)
	cmd.RunE = cmd.run
	return cmd
}

func (c *SyncCmd) run(cmd *cobra.Command, _ []string) error {
	err := SyncJustToMake(cmd.Context(), c.justfilePath, c.makefilePath)
	if err != nil {
		return err
	}
	return nil
}
