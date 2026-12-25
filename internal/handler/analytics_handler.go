package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/vaboriskin/pulse-analytics/internal/service"
)

type AnalyticsService interface {
	GetEventCount(
		ctx context.Context,
		eventName string,
		minutes int,
	) (int64, error)
}

type AnalyticsHandler struct {
	analyticsService AnalyticsService
}

func NewAnalyticsHandler(analyticsService AnalyticsService) *AnalyticsHandler {
	return &AnalyticsHandler{
		analyticsService: analyticsService,
	}
}

type EventCountResponse struct {
	EventName string `json:"event_name"`
	Count     int64  `json:"count"`
}

func (h *AnalyticsHandler) GetEventCount(w http.ResponseWriter, r *http.Request) {
	eventName := strings.TrimSpace(r.URL.Query().Get("event_name"))

	if eventName == "" {
		http.Error(w, "event_name is required", http.StatusBadRequest)
		return
	}

	minutesStr := r.URL.Query().Get("minutes")

	minutes := 1

	if minutesStr != "" {
		parsedMinutes, err := strconv.Atoi(minutesStr)
		if err != nil {
			http.Error(w, "minutes must be an integer", http.StatusBadRequest)
			return
		}

		minutes = parsedMinutes
	}

	count, err := h.analyticsService.GetEventCount(
		r.Context(),
		eventName,
		minutes,
	)
	if err != nil {
		if errors.Is(err, service.ErrInvalidMinutes) {
			http.Error(w, "minutes must be between 1 and 1440", http.StatusBadRequest)
			return
		}

		http.Error(w, "failed to get event count", http.StatusInternalServerError)
		return
	}

	response := EventCountResponse{
		EventName: eventName,
		Count:     count,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(response); err != nil {
		return
	}
}
