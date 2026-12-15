package config

import (
	"encoding/json"
	"log/slog"
	"os"
)

type Config struct {
	Listen   string   `json:"listen"`
	Database Database `json:"database"`
	Mcp      *McpServerConfig `json:"mcp"`
}

var cfg *Config

const defaultConfigPath = "config.json"

func InitConfig(filePath string) *Config {
	if filePath == "" {
		filePath = defaultConfigPath
	}
	cfg = &Config{}
	cfgFileData, err := os.ReadFile(filePath)
	if err != nil {
		slog.Error("read config file", "error", err)
		return nil
	}
	if err := json.Unmarshal(cfgFileData, cfg); err != nil {
		slog.Error("unmarshal config file", "error", err)
		return nil
	}
	if cfg.Listen == "" {
		cfg.Listen = ":8080"
	}
	if cfg.Database.Driver == "" {
		cfg.Database.Driver = "sqlite"
	}
	if cfg.Database.DSN == "" && cfg.Database.Driver == "sqlite" {
		cfg.Database.DSN = "data/graphedge.db"
	}
	slog.Info("config initialized", "listen", cfg.Listen, "db_driver", cfg.Database.Driver, "mcp", cfg.Mcp != nil && cfg.Mcp.Active())
	return cfg
}

func GetConfig() *Config {
	return cfg
}