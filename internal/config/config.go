package config

import "os"

type Config struct {
	AppHost    string
	AppPort    string
	AppName    string
	AppVersion string
}

func Load() Config {
	return Config{
		AppHost:    envOrDefault("APP_HOST", "0.0.0.0"),
		AppPort:    envOrDefault("APP_PORT", "8080"),
		AppName:    envOrDefault("APP_NAME", "go-multistage"),
		AppVersion: envOrDefault("APP_VERSION", "dev"),
	}
}

func envOrDefault(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}
