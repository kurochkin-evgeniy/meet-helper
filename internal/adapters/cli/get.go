package cli

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

func newGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get <id>",
		Short: "Получить транскрипцию встречи",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.ParseInt(args[0], 10, 64)
			if err != nil {
				return fmt.Errorf("неверный ID: %w", err)
			}
			m, err := client.GetMeeting(cmd.Context(), id)
			if err != nil {
				return err
			}
			if m.Transcription == "" {
				fmt.Println("Транскрипция ещё не готова.")
			} else {
				fmt.Println(m.Transcription)
			}
			return nil
		},
	}
}
