// Package config provides configuration loading and accessors for application settings
package config

import (
	"os"
	"strconv"
)

// TransportConfig holds transport-specific configuration
type TransportConfig struct {
	Type      string          `json:"type"` // "stdio", "sse", "streaming"
	SSE       SSEConfig       `json:"sse"`
	Streaming StreamingConfig `json:"streaming"`
}

// SSEConfig holds SSE transport configuration
type SSEConfig struct {
	Port    int    `json:"port"`
	Host    string `json:"host"`
	Path    string `json:"path"`
	Timeout int    `json:"timeout"` // in seconds
}

// StreamingConfig holds streaming transport configuration
type StreamingConfig struct {
	Port       int    `json:"port"`
	Host       string `json:"host"`
	Protocol   string `json:"protocol"` // "tcp", "websocket"
	BufferSize int    `json:"buffer_size"`
}

// LogConfig holds logging configuration
type LogConfig struct {
	Mode     string `json:"mode"`      // "debug", "info", "error"
	To       string `json:"to"`        // "stdout", "file"
	FilePath string `json:"file_path"` // path for file logging
}

// Config represents the application configuration structure
type Config struct {
	Transport TransportConfig `json:"transport"`
	Log       LogConfig       `json:"log"`
}

// Global configuration instance
var globalConfig = loadConfigFromEnv()

// loadConfigFromEnv loads configuration from environment variables with fallback to defaults
func loadConfigFromEnv() *Config {
	return &Config{
		Transport: TransportConfig{
			Type: getEnvString("TRANSPORT_TYPE", "stdio"),
			SSE: SSEConfig{
				Port:    getEnvInt("SSE_PORT", 8080),
				Host:    getEnvString("SSE_HOST", "localhost"),
				Path:    getEnvString("SSE_PATH", "/mcp"),
				Timeout: getEnvInt("SSE_TIMEOUT", 30),
			},
			Streaming: StreamingConfig{
				Port:       getEnvInt("STREAMING_PORT", 8081),
				Host:       getEnvString("STREAMING_HOST", "localhost"),
				Protocol:   getEnvString("STREAMING_PROTOCOL", "tcp"),
				BufferSize: getEnvInt("STREAMING_BUFFER_SIZE", 4096),
			},
		},
		Log: LogConfig{
			Mode:     getEnvString("LOG_MODE", "info"),
			To:       getEnvString("LOG_TO", "stdout"),
			FilePath: getEnvString("LOG_FILE_PATH", "./logs/mcp-server.log"),
		},
	}
}

// Helper functions to get environment variables with defaults
func getEnvString(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

// GetTransportType returns the configured transport type
func GetTransportType() string {
	return globalConfig.Transport.Type
}

// GetSSEConfig returns the SSE configuration
func GetSSEConfig() SSEConfig {
	return globalConfig.Transport.SSE
}

// GetStreamingConfig returns the streaming configuration
func GetStreamingConfig() StreamingConfig {
	return globalConfig.Transport.Streaming
}

// GetLogMode returns the configured log mode
func GetLogMode() string {
	return globalConfig.Log.Mode
}

// GetLogTo returns where logs should be written
func GetLogTo() string {
	// If transport is stdio, always log to file to avoid interfering with stdio communication
	if globalConfig.Transport.Type == "stdio" {
		return "file"
	}
	return globalConfig.Log.To
}

// GetLogFilePath returns the log file path
func GetLogFilePath() string {
	// If transport is stdio, use a specific log file
	if globalConfig.Transport.Type == "stdio" {
		return "./logs/mcpserverstdio.log"
	}
	return globalConfig.Log.FilePath
}
