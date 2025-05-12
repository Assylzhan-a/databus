package store

import (
	"sync"

	"github.com/assylzhan-a/databus/internal/config"
	"github.com/assylzhan-a/databus/internal/models"
)

type EventStore struct {
	mu     sync.RWMutex
	events []models.Event
	// for communication between store and processor
	eventChan chan models.Event
	config    *config.StoreConfig
}

func NewEventStore(cfg *config.StoreConfig) *EventStore {
	return &EventStore{
		events:    make([]models.Event, 0),
		eventChan: make(chan models.Event, cfg.ChannelBufferSize),
		config:    cfg,
	}
}

func (s *EventStore) Store(event models.Event) {
	s.mu.Lock()
	s.events = append(s.events, event)
	s.mu.Unlock()

	select {
	case s.eventChan <- event:
		// Event sent successfully
	default:
		// Channel is full
	}
}

func (s *EventStore) GetEvents() []models.Event {
	s.mu.RLock()
	defer s.mu.RUnlock()

	eventsCopy := make([]models.Event, len(s.events))
	copy(eventsCopy, s.events)

	return eventsCopy
}

func (s *EventStore) GetEventChannel() <-chan models.Event {
	return s.eventChan
}

func (s *EventStore) Close() {
	close(s.eventChan)
}
