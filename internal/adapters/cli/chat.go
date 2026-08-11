package cli

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

func newChatCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "chat <meeting_id> <text>",
		Short: "Задать вопрос по материалам встречи",
		Args:  cobra.MinimumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			meetingID, err := strconv.ParseInt(args[0], 10, 64)
			if err != nil {
				return fmt.Errorf("неверный ID: %w", err)
			}
			question := strings.Join(args[1:], " ")
			qa, err := client.Chat(cmd.Context(), meetingID, question)
			if err != nil {
				return err
			}
			fmt.Printf("Вопрос: %s\nОтвет: %s\n", qa.Question, qa.Answer)
			return nil
		},
	}
}
