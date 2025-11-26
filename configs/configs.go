package configs

import (
	"log/slog"
	"os"
	"path"
	"strconv"
)

// Config описывает конфигурацию приложения.
type Config struct {
	App      AppConfig
	Logging  LoggingConfig
	Database DatabaseConfig
	Midi     MidiConfig
	LLM      LLMConfig
}

type AppConfig struct {
	HTTPAddr string
	MCPAddr  string
}

type LoggingConfig struct {
	Mode string
}

type DatabaseConfig struct {
	SQLitePath string
}

type MidiConfig struct {
	DefaultDeviceID string
	Channel         int
}

type LLMConfig struct {
	Endpoint string
	APIKey   string
	Model    string
	Timeout  string
}

// LoadConfig загружает конфигурацию из .env и переменных окружения.
func LoadConfig() *Config {
	dir, err := os.Getwd()
	if err != nil {
		slog.Warn("cannot get working directory", "error", err)
	}

	envPath := path.Join(dir, ".env")
	_ = envPath // placeholder: загрузку .env можно добавить при необходимости

	return &Config{
		App: AppConfig{
			HTTPAddr: getenvDefault("APP_HTTP_ADDR", ":8080"),
			MCPAddr:  getenvDefault("APP_MCP_ADDR", ":8081"),
		},
		Logging: LoggingConfig{
			Mode: getenvDefault("LOGGING_MODE", "development"),
		},
		Database: DatabaseConfig{
			SQLitePath: getenvDefault("SQLITE_PATH", "./data/presets.db"),
		},
		Midi: MidiConfig{
			DefaultDeviceID: os.Getenv("MIDI_DEVICE_ID"),
			Channel:         getenvIntDefault("MIDI_CHANNEL", 1),
		},
		LLM: LLMConfig{
			Endpoint: os.Getenv("LLM_ENDPOINT"),
			APIKey:   os.Getenv("LLM_API_KEY"),
			Model:    os.Getenv("LLM_MODEL"),
			Timeout:  getenvDefault("LLM_TIMEOUT", "10s"),
		},
	}
}

func getenvDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getenvIntDefault(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		// best-effort parse; on error return default
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return def
}
