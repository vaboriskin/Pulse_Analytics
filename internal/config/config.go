package config

import (
	"fmt"
	"os"
)

type Config struct {
	DatabaseURL string
	KafkaBroker string
	KafkaTopic  string
	RedisAddr   string
}

func Load() (*Config, error) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is not set")
	}

	kafkaBroker := os.Getenv("KAFKA_BROKER")
	if kafkaBroker == "" {
		kafkaBroker = "localhost:9092"
	}

	kafkaTopic := os.Getenv("KAFKA_TOPIC")
	if kafkaTopic == "" {
		kafkaTopic = "events"
	}

	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}

	return &Config{
		DatabaseURL: databaseURL,
		KafkaBroker: kafkaBroker,
		KafkaTopic:  kafkaTopic,
		RedisAddr:   redisAddr,
	}, nil
}
