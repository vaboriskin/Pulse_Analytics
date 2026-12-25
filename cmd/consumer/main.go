package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"github.com/vaboriskin/pulse-analytics/internal/config"
	"github.com/vaboriskin/pulse-analytics/internal/kafka"
	"github.com/vaboriskin/pulse-analytics/internal/redis"
	"github.com/vaboriskin/pulse-analytics/internal/repository"
	"github.com/vaboriskin/pulse-analytics/internal/service"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	db, err := repository.NewPostgresPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("connect to PostgreSQL: %v", err)
	}
	defer func() {
		log.Println("Closing PostgreSQL connection pool")
		db.Close()
	}()

	redisClient, err := redis.NewClient(ctx, cfg.RedisAddr)
	if err != nil {
		log.Fatalf("connect to Redis: %v", err)
	}
	log.Printf("Connected to Redis: %s", cfg.RedisAddr)
	defer func() {
		log.Println("Closing Redis connection")
		if err := redisClient.Close(); err != nil {
			log.Printf("Error closing Redis: %v", err)
		}
	}()

	eventRepo := repository.NewEventRepository(db)
	eventCounter := redis.NewEventCounter(redisClient)
	consumerService := service.NewConsumerService(eventRepo, eventCounter)

	log.Println("Starting Pulse Analytics Consumer")
	log.Printf("Kafka broker: %s", cfg.KafkaBroker)
	log.Printf("Kafka topic: %s", cfg.KafkaTopic)
	log.Println("Consumer group: pulse-analytics-consumer")
	log.Println("Waiting for events...")

	retryDelay := time.Second
	maxRetryDelay := 30 * time.Second

	for {
		if ctx.Err() != nil {
			break
		}

		log.Println("Starting Kafka consumer...")

		consumer := kafka.NewConsumer(
			cfg.KafkaBroker,
			cfg.KafkaTopic,
			"pulse-analytics-consumer",
		)

		err := consumer.Consume(ctx, consumerService.Handle)

		log.Println("Consumer.Consume() returned")

		log.Println("Closing Kafka consumer...")

		if closeErr := consumer.Close(); closeErr != nil {
			log.Printf("Error closing Kafka consumer: %v", closeErr)
		}

		log.Println("Kafka consumer closed")

		if ctx.Err() != nil {
			break
		}

		if err == nil {
			break
		}

		log.Printf("Consumer error: %v", err)
		log.Printf("Restarting consumer in %s...", retryDelay)

		timer := time.NewTimer(retryDelay)

		select {
		case <-ctx.Done():
			timer.Stop()
		case <-timer.C:
		}

		if ctx.Err() != nil {
			break
		}

		retryDelay *= 2
		if retryDelay > maxRetryDelay {
			retryDelay = maxRetryDelay
		}
	}

	log.Println("Shutdown signal received")
	log.Println("Stopping Pulse Analytics Consumer...")
}
