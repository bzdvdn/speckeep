package cli

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
	"speckeep/src/internal/specs"
)

func newShowSpecCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show-spec <name> [path]",
		Short: "Show one feature and its artifacts",
		Args:  cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			root := "."
			if len(args) == 2 {
				root = args[1]
			}

			content, err := specs.Show(context.Background(), root, args[0])
			if err != nil {
				return err
			}

			fmt.Fprint(cmd.OutOrStdout(), content)
			return nil
		},
	}
}
