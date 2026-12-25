package service

import (
	"context"
	"errors"
	"testing"

	"github.com/vaboriskin/pulse-analytics/internal/model"
)

type mockEventStorage struct {
	calls    int
	createFn func(ctx context.Context, event *model.Event) error
}

type mockEventCounter struct {
	calls int
	err   error
}

func (m *mockEventCounter) Increment(
	ctx context.Context,
	eventID string,
	eventName string,
) error {
	m.calls++
	return m.err
}

func (m *mockEventStorage) Create(ctx context.Context, event *model.Event) error {
	m.calls++

	if m.createFn != nil {
		return m.createFn(ctx, event)
	}

	return nil
}

func TestConsumerService_Handle_Success(t *testing.T) {
	repo := &mockEventStorage{}

	svc := NewConsumerService(repo, &mockEventCounter{})

	payload := []byte(`{
		"id": "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
		"event_name": "order_created",
		"user_id": "user-123",
		"properties": {
			"order_id": "order-456"
		}
	}`)

	err := svc.Handle(context.Background(), payload)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if repo.calls != 1 {
		t.Fatalf("expected 1 repository call, got %d", repo.calls)
	}
}

func TestConsumerService_Handle_RetrySuccess(t *testing.T) {
	calls := 0

	repo := &mockEventStorage{
		createFn: func(ctx context.Context, event *model.Event) error {
			calls++

			if calls == 1 {
				return errors.New("temporary database error")
			}

			return nil
		},
	}

	svc := NewConsumerService(repo, &mockEventCounter{})

	payload := []byte(`{
		"id": "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
		"event_name": "order_created",
		"properties": {}
	}`)

	err := svc.Handle(context.Background(), payload)

	if err != nil {
		t.Fatalf("expected successful retry, got: %v", err)
	}

	if calls != 2 {
		t.Fatalf("expected 2 attempts, got %d", calls)
	}
}

func TestConsumerService_Handle_MaxAttemptsExceeded(t *testing.T) {
	repo := &mockEventStorage{
		createFn: func(ctx context.Context, event *model.Event) error {
			return errors.New("database unavailable")
		},
	}

	svc := NewConsumerService(repo, &mockEventCounter{})

	payload := []byte(`{
		"id": "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
		"event_name": "order_created",
		"properties": {}
	}`)

	err := svc.Handle(context.Background(), payload)

	if err == nil {
		t.Fatal("expected error after max attempts")
	}

	if repo.calls != 3 {
		t.Fatalf("expected 3 attempts, got %d", repo.calls)
	}
}

func TestConsumerService_Handle_InvalidJSON(t *testing.T) {
	repo := &mockEventStorage{}
	svc := NewConsumerService(repo, &mockEventCounter{})

	payload := []byte(`{"event_name": `)

	err := svc.Handle(context.Background(), payload)

	if err == nil {
		t.Fatal("expected error for invalid JSON")
	}

	if repo.calls != 0 {
		t.Fatalf("repository should not be called, got %d calls", repo.calls)
	}
}

func TestConsumerService_Handle_ContextCanceledDuringRetry(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	repo := &mockEventStorage{
		createFn: func(ctx context.Context, event *model.Event) error {
			cancel()
			return errors.New("temporary database error")
		},
	}

	svc := NewConsumerService(repo, &mockEventCounter{})

	payload := []byte(`{
        "id": "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
        "event_name": "order_created",
        "properties": {}
    }`)

	err := svc.Handle(ctx, payload)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got: %v", err)
	}

	if repo.calls != 1 {
		t.Fatalf("expected 1 repository call, got %d", repo.calls)
	}
}

func TestConsumerService_Handle_CallsCounter(t *testing.T) {
	repo := &mockEventStorage{}
	counter := &mockEventCounter{}

	svc := NewConsumerService(repo, counter)

	payload := []byte(`{
        "id": "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
        "event_name": "order_created",
        "properties": {}
    }`)

	if err := svc.Handle(context.Background(), payload); err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if repo.calls != 1 {
		t.Fatalf("expected 1 repository call, got %d", repo.calls)
	}

	if counter.calls != 1 {
		t.Fatalf("expected 1 counter call, got %d", counter.calls)
	}
}
