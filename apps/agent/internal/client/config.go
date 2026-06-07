package client

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Config struct {
	ServerURL  string `json:"server_url"`
	AgentID    string `json:"agent_id"`
	AgentToken string `json:"agent_token"`
}

func GetConfigPath() string {
	// For dev, use local dir. In prod, use /etc/fleet-agent/config.json
	return "config.json"
}

func LoadConfig() (*Config, error) {
	path := GetConfigPath()
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var c Config
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, err
	}
	return &c, nil
}

func SaveConfig(c *Config) error {
	path := GetConfigPath()
	os.MkdirAll(filepath.Dir(path), 0755)
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0644)
}
