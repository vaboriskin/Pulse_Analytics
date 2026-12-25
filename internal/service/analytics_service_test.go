package service

import (
	"context"
	"errors"
	"testing"
)

// Mock Redis-счётчика.
// Вместо настоящего Redis возвращает заранее заданные значения.
type mockEventCounterReader struct {
	count int64
	err   error

	calls int
}

func (m *mockEventCounterReader) GetEventCount(
	ctx context.Context,
	eventName string,
	minutes int,
) (int64, error) {
	m.calls++

	return m.count, m.err
}

// Проверяем успешное получение количества событий.
func TestAnalyticsService_GetEventCount_Success(t *testing.T) {
	counter := &mockEventCounterReader{
		count: 15,
	}

	service := NewAnalyticsService(counter)

	count, err := service.GetEventCount(
		context.Background(),
		"order_created",
		15,
	)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if count != 15 {
		t.Errorf("expected count 15, got %d", count)
	}

	if counter.calls != 1 {
		t.Errorf("expected 1 call, got %d", counter.calls)
	}
}

// Проверяем, что сервис отклоняет некорректный период.
func TestAnalyticsService_GetEventCount_InvalidMinutes(t *testing.T) {
	counter := &mockEventCounterReader{}

	service := NewAnalyticsService(counter)

	_, err := service.GetEventCount(
		context.Background(),
		"order_created",
		1500,
	)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if counter.calls != 0 {
		t.Errorf("expected 0 calls, got %d", counter.calls)
	}
}

// Проверяем минимальную допустимую границу.
func TestAnalyticsService_GetEventCount_MinMinutes(t *testing.T) {
	counter := &mockEventCounterReader{
		count: 3,
	}

	service := NewAnalyticsService(counter)

	count, err := service.GetEventCount(
		context.Background(),
		"order_created",
		1,
	)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if count != 3 {
		t.Errorf("expected count 3, got %d", count)
	}
}

// Проверяем максимальную допустимую границу.
func TestAnalyticsService_GetEventCount_MaxMinutes(t *testing.T) {
	counter := &mockEventCounterReader{
		count: 100,
	}

	service := NewAnalyticsService(counter)

	count, err := service.GetEventCount(
		context.Background(),
		"order_created",
		1440,
	)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if count != 100 {
		t.Errorf("expected count 100, got %d", count)
	}
}

// Проверяем обработку ошибки Redis.
func TestAnalyticsService_GetEventCount_CounterError(t *testing.T) {
	counter := &mockEventCounterReader{
		err: errors.New("redis connection failed"),
	}

	service := NewAnalyticsService(counter)

	_, err := service.GetEventCount(
		context.Background(),
		"order_created",
		15,
	)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if !errors.Is(err, counter.err) {
		t.Errorf("expected redis error, got %v", err)
	}
}
