package cli

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

func newDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "delete <id>",
		Short: "Удалить встречу и все связанные данные",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.ParseInt(args[0], 10, 64)
			if err != nil {
				return fmt.Errorf("неверный ID: %w", err)
			}
			if err := client.Delete(cmd.Context(), id); err != nil {
				return err
			}
			fmt.Printf("Встреча %d удалена.\n", id)
			return nil
		},
	}
}
