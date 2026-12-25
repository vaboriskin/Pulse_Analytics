package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/vaboriskin/pulse-analytics/internal/model"
)

type EventPublisher interface {
	Publish(ctx context.Context, key []byte, value []byte) error
}

type EventRepository interface {
	Create(ctx context.Context, event *model.Event) error
}

type EventService struct {
	publisher EventPublisher
}

func NewEventService(publisher EventPublisher) *EventService {
	return &EventService{
		publisher: publisher,
	}
}

func (s *EventService) Create(ctx context.Context, event *model.Event) error {
	event.EventName = strings.TrimSpace(event.EventName)

	if event.EventName == "" {
		return ErrEmptyEventName
	}

	if len(event.EventName) > 100 {
		return errors.New("event name must not exceed 100 char")
	}

	if len(event.Properties) == 0 {
		event.Properties = json.RawMessage(`{}`)
	}
	if !json.Valid(event.Properties) || event.Properties[0] != '{' {
		return ErrInvalidProperties
	}

	if event.ID == uuid.Nil {
		event.ID = uuid.New()
	}

	if event.OccurredAt.IsZero() {
		event.OccurredAt = time.Now().UTC()
	}

	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}

	return s.publisher.Publish(ctx, []byte(event.ID.String()), payload)
}
