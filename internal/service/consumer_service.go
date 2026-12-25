package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/vaboriskin/pulse-analytics/internal/model"
)

type EventStorage interface {
	Create(ctx context.Context, event *model.Event) error
}

type EventCounter interface {
	Increment(ctx context.Context, eventID string, eventName string) error
}

type ConsumerService struct {
	repo    EventStorage
	counter EventCounter
}

func NewConsumerService(repo EventStorage, counter EventCounter) *ConsumerService {
	return &ConsumerService{repo: repo, counter: counter}
}

func (s *ConsumerService) Handle(ctx context.Context, payload []byte) error {
	var event model.Event

	if err := json.Unmarshal(payload, &event); err != nil {
		return fmt.Errorf("unmarshal event: %w", err)
	}

	userID := "<nil>"
	if event.UserID != nil {
		userID = *event.UserID
	}

	log.Printf(
		"Received event: id=%s name=%s user_id=%s",
		event.ID,
		event.EventName,
		userID,
	)

	const maxAttempts = 3

	var err error
	saved := false

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		err = s.repo.Create(ctx, &event)

		if err == nil {
			saved = true
			break
		}

		log.Printf(
			"Failed to save event: id=%s attempt=%d/%d error=%v",
			event.ID,
			attempt,
			maxAttempts,
			err,
		)

		if attempt == maxAttempts {
			break
		}

		delay := time.Duration(attempt) * time.Second

		log.Printf("Retrying in %s...", delay)

		timer := time.NewTimer(delay)

		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}

	if !saved {
		return fmt.Errorf(
			"failed to save event after %d attempts: %w",
			maxAttempts,
			err,
		)
	}

	// Update Redis counter after successful database operation.
	if err := s.counter.Increment(
		ctx,
		event.ID.String(),
		event.EventName,
	); err != nil {
		return fmt.Errorf("increment Redis counter: %w", err)
	}

	log.Printf(
		"Event processed successfully: id=%s name=%s",
		event.ID,
		event.EventName,
	)

	return nil
}
