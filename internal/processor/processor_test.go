package processor

import (
	"io"
	"log"
	"strings"
	"testing"
	"time"

	"github.com/assylzhan-a/databus/internal/config"
	"github.com/assylzhan-a/databus/internal/models"
)

type MockEventStore struct {
	eventChan chan models.Event
}

func NewMockEventStore() *MockEventStore {
	return &MockEventStore{
		eventChan: make(chan models.Event, 10),
	}
}

func (m *MockEventStore) GetEventChannel() <-chan models.Event {
	return m.eventChan
}

func (m *MockEventStore) SendEvent(event models.Event) {
	m.eventChan <- event
}

func (m *MockEventStore) Close() {
	close(m.eventChan)
}

func TestProcessorStartStop(t *testing.T) {
	mockStore := NewMockEventStore()
	logger := log.New(io.Discard, "", 0)

	processorConfig := &config.ProcessorConfig{
		NumWorkers: 3,
	}

	processor := NewEventProcessor(mockStore, logger, processorConfig)

	processor.Start()

	time.Sleep(50 * time.Millisecond)

	processor.Stop()

}

func TestEventProcessing(t *testing.T) {
	mockStore := NewMockEventStore()

	var logBuffer strings.Builder
	logger := log.New(&logBuffer, "", 0)

	processorConfig := &config.ProcessorConfig{
		NumWorkers: 1,
	}

	processor := NewEventProcessor(mockStore, logger, processorConfig)

	processor.Start()

	testEvent := models.Event{
		ID:        "test-event",
		Timestamp: time.Now(),
		Payload:   "test-payload",
	}
	mockStore.SendEvent(testEvent)

	time.Sleep(100 * time.Millisecond)

	processor.Stop()

	logOutput := logBuffer.String()

	expectedProcessedPayload := strings.ToUpper(testEvent.Payload)
	if !strings.Contains(logOutput, expectedProcessedPayload) {
		t.Errorf("Expected log to contain processed payload '%s', but got: %s",
			expectedProcessedPayload, logOutput)
	}

	if !strings.Contains(logOutput, testEvent.ID) {
		t.Errorf("Expected log to contain event ID '%s', but got: %s",
			testEvent.ID, logOutput)
	}
}

func TestProcessEvent(t *testing.T) {
	mockStore := NewMockEventStore()
	logger := log.New(io.Discard, "", 0)
	processorConfig := &config.ProcessorConfig{
		NumWorkers: 1,
	}
	processor := NewEventProcessor(mockStore, logger, processorConfig)

	testEvent := models.Event{
		ID:        "test-event",
		Timestamp: time.Now(),
		Payload:   "test-payload",
	}

	processed := processor.processEvent(testEvent)

	if processed.Payload != strings.ToUpper(testEvent.Payload) {
		t.Errorf("Expected payload to be uppercase '%s', got '%s'",
			strings.ToUpper(testEvent.Payload), processed.Payload)
	}

	if processed.ID != testEvent.ID {
		t.Errorf("Expected processed event to contain original ID '%s', got '%s'",
			testEvent.ID, processed.ID)
	}

	if processed.OriginalPayload != testEvent.Payload {
		t.Errorf("Expected OriginalPayload to be '%s', got '%s'",
			testEvent.Payload, processed.OriginalPayload)
	}

	if processed.ProcessedAt.IsZero() {
		t.Error("Expected ProcessedAt to be set, but it was zero")
	}
}
