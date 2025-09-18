package config

import (
	"log"
	"os"
	"strconv"
	"time"
)

type Config struct {
	ServerAddress         string
	WebhookTimeout        time.Duration
	MaxConcurrentWebhooks int
}

func New() *Config {
	return &Config{
		ServerAddress:         getEnv("SERVER_ADDRESS", ":8080"),
		WebhookTimeout:        parseTimeout(getEnv("WEBHOOK_TIMEOUT_SECONDS", "5")),
		MaxConcurrentWebhooks: parseMaxConcurrentWebhooks(getEnv("MAX_CONCURRENT_WEBHOOKS", "10")),
	}
}

func parseMaxConcurrentWebhooks(s string) int {
	concurrent, err := strconv.Atoi(s)
	if err != nil {
		log.Fatalf("Failed to parse max concurrent webhooks '%s': %v. Expected a valid integer", s, err)
	}

	if concurrent <= 0 {
		log.Fatalf("Invalid max concurrent webhooks '%d': max concurrent must be greater than 0", concurrent)
	}

	return concurrent
}

func parseTimeout(timeoutStr string) time.Duration {
	seconds, err := strconv.Atoi(timeoutStr)
	if err != nil {
		log.Fatalf("Failed to parse webhook timeout '%s': %v. Expected a valid integer representing seconds", timeoutStr, err)
	}

	if seconds <= 0 {
		log.Fatalf("Invalid webhook timeout '%d' seconds: timeout must be greater than 0", seconds)
	}

	return time.Duration(seconds) * time.Second
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
