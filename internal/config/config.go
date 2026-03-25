package config

import (
	"os"

	"github.com/joho/godotenv"
)

// Config holds all environment-based configuration.
type Config struct {
	ServerPort        string
	ServerHost        string
	GeoIPDBPath       string
	CampaignsJSONPath string
	LogLevel          string
	LogFormat         string
	DatabaseURL       string
	RedisURL          string
	AdminAPIKey       string
}

// LoadConfig reads the .env file and populates the Config struct.
func LoadConfig() (*Config, error) {
	_ = godotenv.Load() // Optional: ignore error if .env doesn't exist (useful for Docker)

	return &Config{
		ServerPort:        getEnv("SERVER_PORT", "3000"),
		ServerHost:        getEnv("SERVER_HOST", "0.0.0.0"),
		GeoIPDBPath:       getEnv("GEOIP_DB_PATH", "GeoLite2-Country.mmdb"),
		CampaignsJSONPath: getEnv("CAMPAIGNS_JSON_PATH", "campaigns.json"),
		LogLevel:          getEnv("LOG_LEVEL", "info"),
		LogFormat:         getEnv("LOG_FORMAT", "text"),
		// Critical infrastructure URLs should NOT have hardcoded credentials in the code
		DatabaseURL: getEnv("DATABASE_URL", ""),
		RedisURL:    getEnv("REDIS_URL", ""),
		// Admin API Key must be provided via environment for security
		AdminAPIKey: getEnv("ADMIN_API_KEY", ""),
	}, nil
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
