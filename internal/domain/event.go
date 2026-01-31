package domain

import (
	"errors"
	"time"
)

// Event represents a single telemetry event.
type Event struct {
	ID        string                 `json:"id"`
	Source    string                 `json:"source"`
	Timestamp time.Time              `json:"timestamp"`
	Payload   map[string]interface{} `json:"payload"`
}

// Validate checks if the event has all required fields.
func (e *Event) Validate() error {
	if e.ID == "" {
		return errors.New("missing event id")
	}
	if e.Source == "" {
		return errors.New("missing event source")
	}
	if e.Timestamp.IsZero() {
		return errors.New("missing event timestamp")
	}
	if e.Payload == nil {
		return errors.New("missing event payload")
	}
	return nil
}
