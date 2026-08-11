package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newFindCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "find <keyword>",
		Short: "Поиск встреч по ключевому слову",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			meetings, err := client.Search(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			if len(meetings) == 0 {
				fmt.Println("Ничего не найдено.")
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
