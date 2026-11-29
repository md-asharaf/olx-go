package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port        string
	Env         string
	DatabaseUrl string
	LogLevel    string
}

func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		return Config{}, fmt.Errorf("load .env: %w", err)
	}

	port := os.Getenv("PORT")
	if port == "" {
		return Config{}, fmt.Errorf("PORT is required")
	}

	env := os.Getenv("ENV")
	if env == "" {
		return Config{}, fmt.Errorf("ENV is required")
	}

	dbUrl := os.Getenv("DATABASE_URL")
	if dbUrl == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}

	logLevel := os.Getenv("LOG_LEVEL")
	if logLevel == "" {
		logLevel = "INFO"
	}

	return Config{
		Port:        port,
		Env:         env,
		DatabaseUrl: dbUrl,
		LogLevel:    logLevel,
	}, nil
}
