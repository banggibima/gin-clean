package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort        int
	DatabaseURL    string
	RedisURL       string
	RabbitMQURL    string
	MinIOEndpoint  string
	MinIOPort      int
	MinIOAccessKey string
	MinIOSecretKey string
	MinIOBucket    string
	JWTSecret      string
	JWTExpiresIn   string
}

var Env = loadConfig()

func loadConfig() Config {
	_ = godotenv.Load()

	return Config{
		AppPort:        getInt("APP_PORT", 3000),
		DatabaseURL:    getString("DATABASE_URL"),
		RedisURL:       getString("REDIS_URL"),
		RabbitMQURL:    getString("RABBITMQ_URL"),
		MinIOEndpoint:  getString("MINIO_ENDPOINT"),
		MinIOPort:      getInt("MINIO_PORT", 9000),
		MinIOAccessKey: getString("MINIO_ACCESS_KEY"),
		MinIOSecretKey: getString("MINIO_SECRET_KEY"),
		MinIOBucket:    getString("MINIO_BUCKET"),
		JWTSecret:      getString("JWT_SECRET"),
		JWTExpiresIn:   getStringDefault("JWT_EXPIRES_IN", "7d"),
	}
}

func getString(key string) string {
	value := os.Getenv(key)
	if value == "" {
		log.Fatalf("%s is required", key)
	}
	return value
}

func getStringDefault(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

func getInt(key string, defaultValue int) int {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}

	number, err := strconv.Atoi(value)
	if err != nil {
		log.Fatalf("%s must be a number", key)
	}

	return number
}
