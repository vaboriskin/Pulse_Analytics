package repository

import (
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
	"github.com/vaboriskin/pulse-analytics/internal/model"
)

func TestEventRepository_Create(t *testing.T) {
	if err := godotenv.Load("../../.env"); err != nil {
		t.Fatalf("load .env: %v", err)
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		t.Fatal("DATABASE_URL is not set")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	pool, err := NewPostgresPool(ctx, dbURL)
	if err != nil {
		t.Fatalf("connect to PostgreSQL: %v", err)
	}

	defer pool.Close()

	repo := NewEventRepository(pool)

	userID := "integration_test_user"

	event := &model.Event{
		ID:         uuid.New(),
		EventName:  "produc_viewed",
		UserID:     &userID,
		Properties: json.RawMessage(`{"product_id": "iphone_18"}`),
		OccurredAt: time.Now().UTC().Truncate(time.Microsecond),
	}

	if err := repo.Create(ctx, event); err != nil {
		t.Fatalf("create event: %v", err)
	}

	defer func() {
		_, err := pool.Exec(
			context.Background(),
			"DELETE FROM events WHERE id = $1",
			event.ID,
		)
		if err != nil {
			t.Errorf("cleanup test event: %v", err)
		}
	}()

	// Читаем событие непосредственно из PostgreSQL
	var (
		eventName   string
		savedUserID string
		properties  []byte
		occurredAt  time.Time
		createdAt   time.Time
	)

	err = pool.QueryRow(
		ctx,
		`SELECT event_name, user_id, properties, occurred_at, created_at
		 FROM events
		 WHERE id = $1`,
		event.ID,
	).Scan(
		&eventName,
		&savedUserID,
		&properties,
		&occurredAt,
		&createdAt,
	)

	if err != nil {
		t.Fatalf("read event from PostgreSQL: %v", err)
	}

	if eventName != event.EventName {
		t.Errorf("expected event_name %q, got %q", event.EventName, eventName)
	}

	if savedUserID != userID {
		t.Errorf("expected user_id %q, got %q", userID, savedUserID)
	}

	if string(properties) != string(event.Properties) {
		t.Errorf("expected properties %s, got %s", event.Properties, properties)
	}

	if !occurredAt.Equal(event.OccurredAt) {
		t.Errorf("expected occurred_at %v, got %v", event.OccurredAt, occurredAt)
	}

	if createdAt.IsZero() {
		t.Error("expected created_at to be set by PostgreSQL")
	}

	if event.CreatedAt.IsZero() {
		t.Error("expected repository to return created_at")
	}
}

func TestEventRepository_Create_DuplicateID(t *testing.T) {
	// Загружаем настройки
	if err := godotenv.Load("../../.env"); err != nil {
		t.Fatalf("load .env: %v", err)
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		t.Fatal("DATABASE_URL is not set")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	pool, err := NewPostgresPool(ctx, databaseURL)
	if err != nil {
		t.Fatalf("connect to PostgreSQL: %v", err)
	}
	defer pool.Close()

	repo := NewEventRepository(pool)

	userID := "integration_test_user"

	event := &model.Event{
		ID:         uuid.New(),
		EventName:  "product_viewed",
		UserID:     &userID,
		Properties: json.RawMessage(`{"product_id":"iphone_18"}`),
		OccurredAt: time.Now().UTC(),
	}

	// Первая запись должна пройти успешно
	if err := repo.Create(ctx, event); err != nil {
		t.Fatalf("first create: %v", err)
	}

	// Удаляем запись после завершения теста
	defer func() {
		_, err := pool.Exec(
			context.Background(),
			"DELETE FROM events WHERE id = $1",
			event.ID,
		)
		if err != nil {
			t.Errorf("cleanup test event: %v", err)
		}
	}()

	// Вторая запись с тем же UUID должна завершиться ошибкой
	duplicateEvent := &model.Event{
		ID:         event.ID,
		EventName:  "button_clicked",
		UserID:     &userID,
		Properties: json.RawMessage(`{"button_id":"buy"}`),
		OccurredAt: time.Now().UTC(),
	}

	err = repo.Create(ctx, duplicateEvent)

	if err != nil {
		t.Fatalf("expected no error for duplicate event, got: %v", err)
	}

	var count int

	err = pool.QueryRow(
		ctx,
		"SELECT COUNT(*) FROM events WHERE id = $1",
		event.ID,
	).Scan(&count)

	if err != nil {
		t.Fatalf("count events: %v", err)
	}

	if count != 1 {
		t.Fatalf("expected 1 event, got %d", count)
	}
}
