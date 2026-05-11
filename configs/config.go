package configs

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type DBConfig struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
}

type Config struct {
	DBConfig DBConfig
}

func LoadConfig() *Config {
	if err := godotenv.Load(".env"); err != nil {
		log.Println("config: .env not loaded (using process env only):", err)
	}

	return &Config{
		DBConfig: DBConfig{
			DBHost:     getEnv("DB_HOST", "localhost"),
			DBPort:     getEnv("DB_PORT", "3306"),
			DBUser:     getEnv("DB_USER", "root"),
			DBPassword: getEnv("DB_PASSWORD", "12345"),
			DBName:     getEnv("DB_NAME", "go_cache"),
		},
	}
}

func getEnv(key string, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
