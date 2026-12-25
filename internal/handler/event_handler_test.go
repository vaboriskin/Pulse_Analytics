package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/vaboriskin/pulse-analytics/internal/service"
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

func newTestEventHandler() *EventHandler {
	publisher := &mockEventPublisher{}
	eventService := service.NewEventService(publisher)

	return NewEventHandler(eventService)
}

func TestEventHandler_Create_Success(t *testing.T) {
	h := newTestEventHandler()

	body := `{
		"event_name": "product_viewed",
		"user_id": "user_123",
		"properties": {
			"product_id": "iphone_17"
		}
	}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/events",
		strings.NewReader(body),
	)
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()

	h.Create(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d: %s", rec.Code, rec.Body.String())
	}

	if !strings.Contains(rec.Body.String(), "product_viewed") {
		t.Error("expected response to contain event name")
	}
}

func TestEventHandler_Create_InvalidJSON(t *testing.T) {
	h := newTestEventHandler()

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/events",
		strings.NewReader(`{"event_name":`),
	)
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()

	h.Create(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rec.Code)
	}
}

func TestEventHandler_Create_UnsupportedContentType(t *testing.T) {
	h := newTestEventHandler()

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/events",
		strings.NewReader(`{"event_name":"product_viewed"}`),
	)
	req.Header.Set("Content-Type", "text/plain")

	rec := httptest.NewRecorder()

	h.Create(rec, req)

	if rec.Code != http.StatusUnsupportedMediaType {
		t.Errorf("expected status 415, got %d", rec.Code)
	}
}
