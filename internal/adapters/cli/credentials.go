// internal/adapters/cli/credentials.go
package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Credentials struct {
	ServerURL string `json:"server"`
	APIKey    string `json:"api_key"`
	UserID    int64  `json:"user_id"`
}

func credPath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(exe), ".meet-cli.json"), nil
}

func saveCredentials(c Credentials) error {
	path, err := credPath()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}

func loadCredentials() (*Credentials, error) {
	path, err := credPath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var c Credentials
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, err
	}
	return &c, nil
}

// Тестовые обёртки для экспорта из пакета unit.
var SaveCredentialsForTest = saveCredentials
var LoadCredentialsForTest = loadCredentials
var CredPathForTest = credPath
