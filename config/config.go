package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	IBKR       IBKRConfig
	Ghostfolio GhostfolioConfig
	Server     ServerConfig
}

type IBKRConfig struct {
	Host      string
	Port      int
	ClientID  int
	AccountID string
}

type GhostfolioConfig struct {
	APIURL string
	APIKey string
}

type ServerConfig struct {
	Port string
}

func Load() (*Config, error) {
	// Load .env file if it exists
	_ = godotenv.Load()

	port, _ := strconv.Atoi(getEnv("IBKR_PORT", "7497"))
	clientID, _ := strconv.Atoi(getEnv("IBKR_CLIENT_ID", "1"))

	return &Config{
		IBKR: IBKRConfig{
			Host:      getEnv("IBKR_HOST", "127.0.0.1"),
			Port:      port,
			ClientID:  clientID,
			AccountID: getEnv("IBKR_ACCOUNT_ID", ""),
		},
		Ghostfolio: GhostfolioConfig{
			APIURL: getEnv("GHOSTFOLIO_API_URL", ""),
			APIKey: getEnv("GHOSTFOLIO_API_KEY", ""),
		},
		Server: ServerConfig{
			Port: getEnv("SERVER_PORT", "8080"),
		},
	}, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
