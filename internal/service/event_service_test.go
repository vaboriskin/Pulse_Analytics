package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/vaboriskin/pulse-analytics/internal/model"
)

type mockEventRepository struct {
	event *model.Event
	err   error
}

func (m *mockEventRepository) Create(ctx context.Context, event *model.Event) error {
	m.event = event
	return m.err
}

func TestEventService_Create(t *testing.T) {
	repo := &mockEventRepository{}
	svc := NewEventService(repo)

	event := &model.Event{
		EventName: "  product_viewed  ",
	}

	err := svc.Create(context.Background(), event)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if event.EventName != "product_viewed" {
		t.Errorf("expected trimmed event name, got %q", event.EventName)
	}

	if event.ID == uuid.Nil {
		t.Error("expected generated UUID")
	}

	if event.OccurredAt.IsZero() {
		t.Error("expected generated occurred_at")
	}

	if string(event.Properties) != "{}" {
		t.Errorf("expected empty JSON object, got %s", event.Properties)
	}

	if repo.event != event {
		t.Error("expected event to be passed to repository")
	}
}

func TestEventService_Create_EmptyEventName(t *testing.T) {
	repo := &mockEventRepository{}
	svc := NewEventService(repo)

	event := &model.Event{
		EventName: "   ",
	}

	err := svc.Create(context.Background(), event)

	if !errors.Is(err, ErrEmptyEventName) {
		t.Errorf("expected ErrEmptyEventName, got %v", err)
	}

	if repo.event != nil {
		t.Error("repository should not be called")
	}
}

func TestEventService_Create_InvalidProperties(t *testing.T) {
	repo := &mockEventRepository{}
	svc := NewEventService(repo)

	event := &model.Event{
		EventName:  "product_viewed",
		Properties: []byte(`["not", "an", "object"]`),
	}

	err := svc.Create(context.Background(), event)

	if !errors.Is(err, ErrInvalidProperties) {
		t.Errorf("expected ErrInvalidProperties, got %v", err)
	}

	if repo.event != nil {
		t.Error("repository should not be called")
	}
}

func TestEventService_Create_RepositoryError(t *testing.T) {
	expectedErr := errors.New("database unavailable")

	repo := &mockEventRepository{
		err: expectedErr,
	}

	svc := NewEventService(repo)

	event := &model.Event{
		EventName:  "product_viewed",
		Properties: []byte(`{}`),
		OccurredAt: time.Now(),
	}

	err := svc.Create(context.Background(), event)

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected repository error, got %v", err)
	}
}
