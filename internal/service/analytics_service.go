package service

import (
	"context"
	"fmt"
)

type EventCounterReader interface {
	GetEventCount(ctx context.Context, eventName string, minutes int) (int64, error)
}

type AnalyticsService struct {
	counter EventCounterReader
}

func NewAnalyticsService(counter EventCounterReader) *AnalyticsService {
	return &AnalyticsService{
		counter: counter,
	}
}

func (s *AnalyticsService) GetEventCount(
	ctx context.Context,
	eventName string,
	minutes int,
) (int64, error) {
	if minutes < 1 || minutes > 1440 {
		return 0, ErrInvalidMinutes
	}

	count, err := s.counter.GetEventCount(ctx, eventName, minutes)
	if err != nil {
		return 0, fmt.Errorf("get event count: %w", err)
	}

	return count, nil
}
