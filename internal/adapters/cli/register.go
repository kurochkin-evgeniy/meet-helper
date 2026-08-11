package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newRegisterCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "register <external_id>",
		Short: "Зарегистрировать пользователя и получить API-ключ",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			key, userID, err := client.Register(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			if err := saveCredentials(Credentials{
				ServerURL: client.baseURL,
				APIKey:    key,
				UserID:    userID,
			}); err != nil {
				return fmt.Errorf("сохранить учётные данные: %w", err)
			}
			fmt.Printf("User ID: %d\nAPI key: %s\n", userID, key)
			return nil
		},
	}}
