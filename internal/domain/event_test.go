package domain_test

import (
	"testing"

	"pulse/internal/domain"
)

func TestEventType_IsValid(t *testing.T) {
	tests := []struct {
		eventType domain.EventType
		want      bool
	}{
		{domain.EventTypeRequest, true},
		{domain.EventTypeAuth, true},
		{domain.EventTypePayment, true},
		{domain.EventTypeError, true},
		{domain.EventType(""), false},
		{domain.EventType("unknown"), false},
		{domain.EventType("REQUEST"), false}, // case-sensitive
	}

	for _, tt := range tests {
		got := tt.eventType.IsValid()
		if got != tt.want {
			t.Errorf("EventType(%q).IsValid() = %v, want %v", tt.eventType, got, tt.want)
		}
	}
}

func TestEvent_Latency_Float64(t *testing.T) {
	want := 123.5
	event := domain.Event{Payload: map[string]any{"latency": want}}

	got := event.Latency()
	if got == nil {
		t.Fatal("expected non-nil latency")
	}
	if *got != want {
		t.Errorf("expected %v, got %v", want, *got)
	}
}

func TestEvent_Latency_Int(t *testing.T) {
	event := domain.Event{Payload: map[string]any{"latency": 200}}

	got := event.Latency()
	if got == nil {
		t.Fatal("expected non-nil latency")
	}
	if *got != 200.0 {
		t.Errorf("expected 200.0, got %v", *got)
	}
}

func TestEvent_Latency_NilPayload(t *testing.T) {
	event := domain.Event{}
	if got := event.Latency(); got != nil {
		t.Errorf("expected nil for nil payload, got %v", got)
	}
}

func TestEvent_Latency_MissingKey(t *testing.T) {
	event := domain.Event{Payload: map[string]any{"other": "value"}}
	if got := event.Latency(); got != nil {
		t.Errorf("expected nil for missing key, got %v", got)
	}
}

func TestEvent_Latency_WrongType(t *testing.T) {
	event := domain.Event{Payload: map[string]any{"latency": "not-a-number"}}
	if got := event.Latency(); got != nil {
		t.Errorf("expected nil for wrong type, got %v", got)
	}
}
