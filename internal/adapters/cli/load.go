package cli

import (
	"fmt"
	"time"

	"meet-helper/internal/domain"

	"github.com/spf13/cobra"
)

func newLoadCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "load <path>",
		Short: "Загрузить аудио или тестовый файл встречи",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := client.UploadMeeting(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			fmt.Printf("Встреча загружена. ID: %d\n", id)

			// поллинг статуса до завершения (таймаут 180s)
			deadline := time.Now().Add(180 * time.Second)
			var lastStatus string
			for {
				st, err := client.GetStatus(cmd.Context(), id)
				if err != nil {
					return err
				}
				if st.Status != lastStatus {
					fmt.Printf("Статус: %s\n", st.Status)
					lastStatus = st.Status
				}
				switch domain.TaskStatus(st.Status) {
				case domain.StatusCompleted:
					return nil
				case domain.StatusFailed:
					return fmt.Errorf("обработка завершилась ошибкой: %s", st.ErrorMessage)
				}
				if time.Now().After(deadline) {
					return fmt.Errorf("таймаут ожидания обработки встречи %d", id)
				}
				select {
				case <-cmd.Context().Done():
					return cmd.Context().Err()
				case <-time.After(500 * time.Millisecond):
				}
			}
		},
	}
}

func newALoadCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "aload <path>",
		Short: "Загрузить аудио или тестовый файл встречи без ожидания",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := client.UploadMeeting(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			fmt.Printf("Встреча загружена. ID: %d\n", id)
			// В отличие от `load` — не поллим `/status`, сразу выходим.
			return nil
		},
	}
}
