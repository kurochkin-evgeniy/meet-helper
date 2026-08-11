package cli

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

func newStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status <id>",
		Short: "Статус обработки встречи",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.ParseInt(args[0], 10, 64)
			if err != nil {
				return fmt.Errorf("неверный ID: %w", err)
			}
			st, err := client.GetStatus(cmd.Context(), id)
			if err != nil {
				return err
			}
			fmt.Printf("Встреча ID: %d\n", st.ID)
			fmt.Printf("  Статус обработки: %s\n", st.Status)
			fmt.Printf("  Создана: %s\n", st.CreatedAt)
			fmt.Printf("  Обновлена: %s\n", st.UpdatedAt)
			if st.ErrorMessage != "" {
				fmt.Printf("  Ошибка: %s\n", st.ErrorMessage)
			}
			return nil
		},
	}
}
