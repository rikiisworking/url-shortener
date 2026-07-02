package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	DBHost          string
	DBPort          string
	DBUser          string
	DBPassword      string
	DBName          string
	RedisAddr       string
	ServerPort      string
	ShortCodeLength int
	RateLimitMax    int
	RateLimitWindow time.Duration
}

func Load() Config {
	shortLen, _ := strconv.Atoi(getEnv("SHORT_CODE_LENGTH", "7"))
	rateMax, _ := strconv.Atoi(getEnv("RATE_LIMIT_MAX", "10"))
	rateWindowSec, _ := strconv.Atoi(getEnv("RATE_LIMIT_WINDOW_SECONDS", "60"))

	return Config{
		DBHost:          getEnv("DB_HOST", "localhost"),
		DBPort:          getEnv("DB_PORT", "5432"),
		DBUser:          getEnv("DB_USER", "postgres"),
		DBPassword:      getEnv("DB_PASSWORD", "password"),
		DBName:          getEnv("DB_NAME", "urlshortener"),
		RedisAddr:       getEnv("REDIS_ADDR", "localhost:6379"),
		ServerPort:      getEnv("PORT", "8080"),
		ShortCodeLength: shortLen,
		RateLimitMax:    rateMax,
		RateLimitWindow: time.Duration(rateWindowSec) * time.Second,
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
