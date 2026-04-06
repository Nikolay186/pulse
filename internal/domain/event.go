package domain

import "time"

type EventType string

const (
	EventTypeRequest EventType = "request"
	EventTypeAuth    EventType = "auth"
	EventTypePayment EventType = "payment"
	EventTypeError   EventType = "error"
)

func (et EventType) IsValid() bool {
	switch et {
	case EventTypeRequest, EventTypeAuth, EventTypePayment, EventTypeError:
		return true
	}
	return false
}

type Event struct {
	ID        string         `json:"id"`
	Source    string         `json:"source" binding:"required"`
	Type      EventType      `json:"type" binding:"required"`
	Timestamp time.Time      `json:"timestamp" binding:"required"`
	Payload   map[string]any `json:"payload"`
}

func (e Event) Latency() *float64 {
	if e.Payload == nil {
		return nil
	}

	latency, ok := e.Payload["latency"]
	if !ok {
		return nil
	}

	switch value := latency.(type) {
	case float64:
		return &value
	case int:
		vconverted := float64(value)
		return &vconverted
	default:
		return nil
	}
}
