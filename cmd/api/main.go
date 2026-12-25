package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"github.com/vaboriskin/pulse-analytics/internal/config"
	"github.com/vaboriskin/pulse-analytics/internal/handler"
	"github.com/vaboriskin/pulse-analytics/internal/kafka"
	"github.com/vaboriskin/pulse-analytics/internal/redis"
	"github.com/vaboriskin/pulse-analytics/internal/service"
)

type HealthResponse struct {
	Status  string `json:"status"`
	Service string `json:"service"`
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println(".env file not found")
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

	producer := kafka.NewProducer(
		cfg.KafkaBroker,
		cfg.KafkaTopic,
	)
	defer func() {
		log.Println("Closing Kafka producer")
		if err := producer.Close(); err != nil {
			log.Printf("Error closing Kafka producer: %v", err)
		}
	}()

	eventService := service.NewEventService(producer)
	eventHandler := handler.NewEventHandler(eventService)
	redisClient, err := redis.NewClient(ctx, cfg.RedisAddr)
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	defer func() {
		log.Println("Closing Redis client")
		if err := redisClient.Close(); err != nil {
			log.Printf("Error closing Redis client: %v", err)
		}
	}()

	eventCounter := redis.NewEventCounter(redisClient)

	analyticsService := service.NewAnalyticsService(eventCounter)

	analyticsHandler := handler.NewAnalyticsHandler(analyticsService)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(HealthResponse{
			Status:  "ok",
			Service: "pulse-analytics-api",
		})
	})

	mux.HandleFunc("POST /api/v1/events", eventHandler.Create)

	mux.HandleFunc("GET /api/v1/analytics/events/count", analyticsHandler.GetEventCount)

	server := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Запускаем HTTP-сервер в отдельной горутине.
	serverErrors := make(chan error, 1)

	go func() {
		log.Println("Starting Pulse Analytics API on :8080")

		if err := server.ListenAndServe(); err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
		}

		close(serverErrors)
	}()

	select {
	case <-ctx.Done():
		log.Println("Shutdown signal received")
	case err := <-serverErrors:
		if err != nil {
			log.Printf("HTTP server error: %v", err)
		}
	}
	log.Println("Stopping Pulse Analytics API...")

	shutdownCtx, cancle := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancle()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("Graceful shutdown failed: %v", err)

		if closeErr := server.Close(); closeErr != nil {
			log.Printf("Force close failed: %v", closeErr)
		}
	}

	log.Println("HTTP server stopped")
}
