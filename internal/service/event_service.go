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

type EventRepository interface {
	Create(ctx context.Context, event *model.Event) error
}

type EventService struct {
	repo EventRepository
}

func NewEventService(repo EventRepository) *EventService {
	return &EventService{
		repo: repo,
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

	return s.repo.Create(ctx, event)
}
