package cli

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

func newRetryCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "retry <id>",
		Short: "Повторить обработку встречи (только для failed)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.ParseInt(args[0], 10, 64)
			if err != nil {
				return fmt.Errorf("неверный ID: %w", err)
			}
			if err := client.Retry(cmd.Context(), id); err != nil {
				return err
			}
			fmt.Printf("Повторная обработка встречи %d запущена.\n", id)
			return nil
		},
	}
}
