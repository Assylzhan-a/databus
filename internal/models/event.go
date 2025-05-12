package models

import (
	"time"
)

type Event struct {
	ID        string    `json:"id"`
	Timestamp time.Time `json:"timestamp"`
	Payload   string    `json:"payload"`
}
type ProcessedEvent struct {
	Event
	OriginalPayload string    `json:"original_payload"`
	ProcessedAt     time.Time `json:"processed_at"`
}
