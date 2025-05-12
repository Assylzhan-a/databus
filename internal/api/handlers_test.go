package api

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/assylzhan-a/databus/internal/models"
)

type MockStore struct {
	events []models.Event
}

func (m *MockStore) Store(event models.Event) {
	m.events = append(m.events, event)
}

func (m *MockStore) GetEvents() []models.Event {
	return m.events
}

func TestCreateEvent(t *testing.T) {
	mockStore := &MockStore{events: make([]models.Event, 0)}
	logger := log.New(os.Stdout, "test: ", log.LstdFlags)
	handler := NewEventHandler(mockStore, logger)

	event := models.Event{
		ID:      "test-event",
		Payload: "test-payload",
	}
	jsonData, _ := json.Marshal(event)

	req, err := http.NewRequest("POST", "/events", bytes.NewBuffer(jsonData))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()

	handler.CreateEvent(rr, req)

	if status := rr.Code; status != http.StatusAccepted {
		t.Errorf("Handler returned wrong status code: got %v want %v", status, http.StatusAccepted)
	}

	if len(mockStore.events) != 1 {
		t.Errorf("Expected 1 event to be stored, got %d", len(mockStore.events))
	}

	if mockStore.events[0].ID != event.ID {
		t.Errorf("Expected event ID %s, got %s", event.ID, mockStore.events[0].ID)
	}

	if mockStore.events[0].Payload != event.Payload {
		t.Errorf("Expected event payload %s, got %s", event.Payload, mockStore.events[0].Payload)
	}
}

func TestGetEvents(t *testing.T) {
	mockStore := &MockStore{
		events: []models.Event{
			{
				ID:        "event1",
				Timestamp: time.Now(),
				Payload:   "payload1",
			},
			{
				ID:        "event2",
				Timestamp: time.Now(),
				Payload:   "payload2",
			},
		},
	}

	logger := log.New(io.Discard, "", 0)
	handler := NewEventHandler(mockStore, logger)

	req, err := http.NewRequest("GET", "/events", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()

	handler.GetEvents(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("Handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var events []models.Event
	err = json.Unmarshal(rr.Body.Bytes(), &events)
	if err != nil {
		t.Fatal(err)
	}

	if len(events) != len(mockStore.events) {
		t.Errorf("Expected %d events, got %d", len(mockStore.events), len(events))
	}
}

func TestHealthCheck(t *testing.T) {
	logger := log.New(io.Discard, "", 0)
	handler := NewEventHandler(&MockStore{}, logger)

	req, err := http.NewRequest("GET", "/health", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()

	handler.HealthCheck(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("Handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var response map[string]string
	err = json.Unmarshal(rr.Body.Bytes(), &response)
	if err != nil {
		t.Fatal(err)
	}

	if response["status"] != "healthy" {
		t.Errorf("Expected status 'healthy', got '%s'", response["status"])
	}
}
