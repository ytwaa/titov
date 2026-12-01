package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port          string
	DatabasePath  string
	SessionSecret string
}

func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		return Config{}, fmt.Errorf("прочитать .env: %w", err)
	}
	cfg := Config{
		Port:          os.Getenv("PORT"),
		DatabasePath:  os.Getenv("DATABASE_PATH"),
		SessionSecret: os.Getenv("SESSION_SECRET"),
	}
	if cfg.Port == "" || cfg.DatabasePath == "" || cfg.SessionSecret == "" {
		return Config{}, fmt.Errorf("задайте PORT, DATABASE_PATH и SESSION_SECRET в .env")
	}
	if len(cfg.SessionSecret) < 16 {
		return Config{}, fmt.Errorf("SESSION_SECRET должен быть не короче 16 символов")
	}
	return cfg, nil
}
