package config

import "os"

type Config struct {
	HTTPServer HTTPConfig
}

type HTTPConfig struct {
	HTTPHost string
	HTTPPort string
}

func LoadConfig() (*Config, error) {
	return &Config{
		HTTPServer: HTTPConfig{
			HTTPHost: getEnv("HTTP_HOST", "localhost"),
			HTTPPort: getEnv("HTTP_PORT", "8000"),
		},
	}, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
