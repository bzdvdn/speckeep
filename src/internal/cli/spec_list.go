package cli

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
	"speckeep/src/internal/specs"
)

func newListSpecsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list-specs [path]",
		Short: "List active features (cards and packages)",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			root := "."
			if len(args) == 1 {
				root = args[0]
			}

			names, err := specs.List(context.Background(), root)
			if err != nil {
				return err
			}

			for _, name := range names {
				fmt.Fprintln(cmd.OutOrStdout(), name)
			}

			return nil
		},
	}
}
