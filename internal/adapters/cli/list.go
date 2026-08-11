package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "Список встреч пользователя",
		RunE: func(cmd *cobra.Command, args []string) error {
			meetings, err := client.ListMeetings(cmd.Context())
			if err != nil {
				return err
			}
			if len(meetings) == 0 {
				fmt.Println("Встреч не найдено.")
				return nil
			}
			for _, m := range meetings {
				fmt.Printf("ID: %d | %s | Статус: %s | %s\n",
					m.ID, m.CreatedAt, m.Status, m.FileName)
			}
			return nil
		},
	}
}
