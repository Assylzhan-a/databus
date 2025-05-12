package api

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/assylzhan-a/databus/internal/models"
)

type EventHandler struct {
	store  eventStoreInterface
	logger *log.Logger
}

type eventStoreInterface interface {
	Store(event models.Event)
	GetEvents() []models.Event
}

func NewEventHandler(store eventStoreInterface, logger *log.Logger) *EventHandler {
	return &EventHandler{
		store:  store,
		logger: logger,
	}
}

func (h *EventHandler) CreateEvent(w http.ResponseWriter, r *http.Request) {
	var event models.Event

	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&event); err != nil {
		h.logger.Printf("Error decoding request body: %v", err)
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if event.ID == "" {
		http.Error(w, "Event ID is required", http.StatusBadRequest)
		return
	}

	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now()
	}

	h.store.Store(event)

	h.logger.Printf("Event received and stored: ID=%s, Payload=%s", event.ID, event.Payload)

	w.WriteHeader(http.StatusAccepted)
}

func (h *EventHandler) GetEvents(w http.ResponseWriter, r *http.Request) {
	events := h.store.GetEvents()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(events)
}

func (h *EventHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "healthy"})
}
