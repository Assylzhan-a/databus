package store

import (
	"testing"
	"time"

	"github.com/assylzhan-a/databus/internal/config"
	"github.com/assylzhan-a/databus/internal/models"
)

func TestEventStore(t *testing.T) {
	storeConfig := &config.StoreConfig{
		ChannelBufferSize: 100,
	}

	store := NewEventStore(storeConfig)

	if len(store.GetEvents()) != 0 {
		t.Errorf("Expected empty event store, got %d events", len(store.GetEvents()))
	}

	events := []models.Event{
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
	}

	for _, event := range events {
		store.Store(event)
	}

	storedEvents := store.GetEvents()
	if len(storedEvents) != len(events) {
		t.Errorf("Expected %d events, got %d", len(events), len(storedEvents))
	}

	eventChan := store.GetEventChannel()

	var receivedEvents []models.Event
	for i := 0; i < len(events); i++ {
		select {
		case event := <-eventChan:
			receivedEvents = append(receivedEvents, event)
		case <-time.After(100 * time.Millisecond):
			t.Errorf("Timed out waiting for event %d", i+1)
		}
	}

	if len(receivedEvents) != len(events) {
		t.Errorf("Expected to receive %d events, got %d", len(events), len(receivedEvents))
	}

	for i, event := range events {
		found := false
		for _, storedEvent := range storedEvents {
			if storedEvent.ID == event.ID && storedEvent.Payload == event.Payload {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Event %d not found in stored events", i)
		}
	}

	store.Close()
}
