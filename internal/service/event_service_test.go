package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/vaboriskin/pulse-analytics/internal/model"
)

type mockEventPublisher struct {
	publishedKey   []byte
	publishedValue []byte
	publishErr     error
	publishCalled  bool
}

func (m *mockEventPublisher) Publish(
	ctx context.Context,
	key []byte,
	value []byte,
) error {
	m.publishCalled = true
	m.publishedKey = key
	m.publishedValue = value

	return m.publishErr
}

func TestEventService_Create(t *testing.T) {
	publisher := &mockEventPublisher{}
	service := NewEventService(publisher)

	event := &model.Event{
		EventName: "  page_viewed  ",
	}

	err := service.Create(context.Background(), event)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if !publisher.publishCalled {
		t.Fatal("expected Publish to be called")
	}

	if event.EventName != "page_viewed" {
		t.Errorf("expected trimmed event name, got %q", event.EventName)
	}

	if event.ID == uuid.Nil {
		t.Error("expected event ID to be generated")
	}

	if len(publisher.publishedValue) == 0 {
		t.Error("expected published message to contain JSON")
	}

	if string(publisher.publishedKey) != event.ID.String() {
		t.Error("expected Kafka key to match event ID")
	}
}

func TestEventService_Create_EmptyEventName(t *testing.T) {
	publisher := &mockEventPublisher{}
	svc := NewEventService(publisher)

	event := &model.Event{
		EventName: "   ",
	}

	err := svc.Create(context.Background(), event)

	if !errors.Is(err, ErrEmptyEventName) {
		t.Errorf("expected ErrEmptyEventName, got %v", err)
	}

	if publisher.publishCalled {
		t.Error("publisher should not be called")
	}
}

func TestEventService_Create_InvalidProperties(t *testing.T) {
	publisher := &mockEventPublisher{}
	svc := NewEventService(publisher)

	event := &model.Event{
		EventName:  "product_viewed",
		Properties: []byte(`["not", "an", "object"]`),
	}

	err := svc.Create(context.Background(), event)

	if !errors.Is(err, ErrInvalidProperties) {
		t.Errorf("expected ErrInvalidProperties, got %v", err)
	}

	if publisher.publishCalled {
		t.Error("publisher should not be called")
	}
}

func TestEventService_Create_PublisherError(t *testing.T) {
	expectedErr := errors.New("kafka unavailable")

	publisher := &mockEventPublisher{
		publishErr: expectedErr,
	}

	svc := NewEventService(publisher)

	event := &model.Event{
		EventName:  "product_viewed",
		Properties: []byte(`{}`),
		OccurredAt: time.Now(),
	}

	err := svc.Create(context.Background(), event)

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected publisher error, got %v", err)
	}

	if !publisher.publishCalled {
		t.Error("expected publisher to be called")
	}
}
