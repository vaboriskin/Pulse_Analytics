package handler

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"

	"github.com/vaboriskin/pulse-analytics/internal/model"
	"github.com/vaboriskin/pulse-analytics/internal/service"
)

type EventHandler struct {
	service *service.EventService
}

func NewEventHandler(service *service.EventService) *EventHandler {
	return &EventHandler{
		service: service,
	}
}

func (h *EventHandler) Create(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Content-Type") != "application/json" {
		http.Error(w, "Content-Type must be application/json", http.StatusUnsupportedMediaType)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // ограничение размера запроса в 1MB

	var event model.Event

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&event); err != nil {
		http.Error(w, "invalid JSON "+err.Error(), http.StatusBadRequest)
		return
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		http.Error(w, "request budy must contain only one JSON object", http.StatusBadRequest)
		return
	}

	if err := h.service.Create(r.Context(), &event); err != nil {
		switch {
		case errors.Is(err, service.ErrEmptyEventName):
			http.Error(w, err.Error(), http.StatusBadRequest)
		case errors.Is(err, service.ErrInvalidProperties):
			http.Error(w, err.Error(), http.StatusBadRequest)
		default:
			log.Printf("failed to create event: %v", err)
			http.Error(w, "failed to create event", http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(event); err != nil {
		log.Printf("failed to encode event response: %v", err)
	}
}
