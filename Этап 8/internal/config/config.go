package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port          string
	DBPath        string
	SessionSecret string
}

func Load() Config {
	// Файл .env необязателен: в другой среде переменные могут быть заданы системой
	_ = godotenv.Load()

	return Config{
		Port:          mustGet("PORT"),
		DBPath:        mustGet("DB_PATH"),
		SessionSecret: mustGet("SESSION_SECRET"),
	}
}

func mustGet(key string) string {
	value := os.Getenv(key)
	if value == "" {
		log.Fatalf("не задана переменная окружения %s (проверь файл .env)", key)
	}
	return value
}
