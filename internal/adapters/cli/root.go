package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var client *Client
var serverURL string
var apiKey string

func Execute(c *Client) {
	if c.apiKey == "" || c.baseURL == "" {
		if creds, err := loadCredentials(); err == nil && creds != nil {
			if c.apiKey == "" {
				c.apiKey = creds.APIKey
			}
			if c.baseURL == "" {
				c.baseURL = creds.ServerURL
			}
		}
	}
	if err := NewRootCommand(c).Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка:", err)
		os.Exit(1)
	}
}

func NewRootCommand(c *Client) *cobra.Command {
	client = c

	root := &cobra.Command{
		Use:          "meet-cli",
		Short:        "Meet Helper - умный помощник для конспектирования встреч",
		SilenceUsage: true,
	}

	root.PersistentFlags().StringVar(&serverURL, "server", client.baseURL, "URL сервера")
	root.PersistentFlags().StringVar(&apiKey, "api-key", client.apiKey, "API-ключ")

	root.PersistentPreRunE = func(cmd *cobra.Command, args []string) error {
		if cmd.Flags().Changed("server") {
			client.baseURL = serverURL
		}
		if cmd.Flags().Changed("api-key") {
			client.apiKey = apiKey
		}
		return nil
	}

	root.AddCommand(
		newRegisterCmd(),
		newLoadCmd(),
		newALoadCmd(),
		newListCmd(),
		newStatusCmd(),
		newGetCmd(),
		newFindCmd(),
		newChatCmd(),
		newRetryCmd(),
		newDeleteCmd(),
	)

	return root
}
