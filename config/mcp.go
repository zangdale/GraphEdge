package config

import "strings"

type McpServerConfig struct {
	Enabled bool   `json:"enabled"`
	Token   string `json:"token"`
}

func (m *McpServerConfig) Active() bool {
	return m != nil && m.Enabled
}

func (m *McpServerConfig) AuthRequired() bool {
	return m != nil && strings.TrimSpace(m.Token) != ""
}
