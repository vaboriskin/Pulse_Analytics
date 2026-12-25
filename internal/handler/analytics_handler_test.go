package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/vaboriskin/pulse-analytics/internal/service"
)

type mockAnalyticsService struct {
	count int64
	err   error
	calls int
}

func (m *mockAnalyticsService) GetEventCount(
	ctx context.Context,
	eventName string,
	minutes int,
) (int64, error) {
	m.calls++
	return m.count, m.err
}

func TestAnalyticsHandler_GetEventCount_Success(t *testing.T) {
	mock := &mockAnalyticsService{count: 10}
	handler := NewAnalyticsHandler(mock)

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/analytics/events/count?event_name=order_created&minutes=15",
		nil,
	)
	rec := httptest.NewRecorder()

	handler.GetEventCount(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	if mock.calls != 1 {
		t.Errorf("expected 1 service call, got %d", mock.calls)
	}
}

func TestAnalyticsHandler_GetEventCount_MissingEventName(t *testing.T) {
	mock := &mockAnalyticsService{}
	handler := NewAnalyticsHandler(mock)

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/analytics/events/count",
		nil,
	)
	rec := httptest.NewRecorder()

	handler.GetEventCount(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rec.Code)
	}

	if mock.calls != 0 {
		t.Errorf("expected 0 service calls, got %d", mock.calls)
	}
}

func TestAnalyticsHandler_GetEventCount_InvalidMinutes(t *testing.T) {
	mock := &mockAnalyticsService{
		err: service.ErrInvalidMinutes,
	}

	handler := NewAnalyticsHandler(mock)

	request := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/analytics/events/count?event_name=order_created&minutes=1500",
		nil,
	)
	recorder := httptest.NewRecorder()

	handler.GetEventCount(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d",
			http.StatusBadRequest, recorder.Code)
	}
}

func TestAnalyticsHandler_GetEventCount_ServiceError(t *testing.T) {
	mock := &mockAnalyticsService{
		err: errors.New("redis connection failed"),
	}
	handler := NewAnalyticsHandler(mock)

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/analytics/events/count?event_name=order_created&minutes=15",
		nil,
	)
	rec := httptest.NewRecorder()

	handler.GetEventCount(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected status %d, got %d",
			http.StatusInternalServerError, rec.Code)
	}
}
