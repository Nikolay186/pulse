package circuitbreaker_test

import (
	"errors"
	"log/slog"
	"testing"
	"time"

	"pulse/internal/circuitbreaker"
)

var logger = slog.Default()
var errTest = errors.New("test error")

func TestCircuitBreaker_ClosedState_Success(t *testing.T) {
	cb := circuitbreaker.New(3, time.Minute, logger)

	if err := cb.Execute(func() error { return nil }); err != nil {
		t.Errorf("expected nil, got %v", err)
	}
}

func TestCircuitBreaker_ClosedState_PassthroughError(t *testing.T) {
	cb := circuitbreaker.New(3, time.Minute, logger)

	err := cb.Execute(func() error { return errTest })
	if !errors.Is(err, errTest) {
		t.Errorf("expected errTest, got %v", err)
	}
}

func TestCircuitBreaker_OpensAfterMaxFailures(t *testing.T) {
	cb := circuitbreaker.New(3, time.Minute, logger)

	for i := 0; i < 3; i++ {
		cb.Execute(func() error { return errTest })
	}

	err := cb.Execute(func() error { return nil })
	if !errors.Is(err, circuitbreaker.ErrOpen) {
		t.Errorf("expected ErrOpen, got %v", err)
	}
}

func TestCircuitBreaker_Open_DoesNotCallFn(t *testing.T) {
	cb := circuitbreaker.New(2, time.Minute, logger)

	for i := 0; i < 2; i++ {
		cb.Execute(func() error { return errTest })
	}

	called := false
	cb.Execute(func() error {
		called = true
		return nil
	})

	if called {
		t.Error("expected fn not to be called when circuit is open")
	}
}

func TestCircuitBreaker_HalfOpen_SuccessCloses(t *testing.T) {
	cb := circuitbreaker.New(2, 10*time.Millisecond, logger)

	for i := 0; i < 2; i++ {
		cb.Execute(func() error { return errTest })
	}
	time.Sleep(20 * time.Millisecond)

	if err := cb.Execute(func() error { return nil }); err != nil {
		t.Errorf("expected nil after recovery, got %v", err)
	}

	if err := cb.Execute(func() error { return nil }); err != nil {
		t.Errorf("expected nil in closed state, got %v", err)
	}
}

func TestCircuitBreaker_HalfOpen_FailureReopens(t *testing.T) {
	cb := circuitbreaker.New(2, 10*time.Millisecond, logger)

	for i := 0; i < 2; i++ {
		cb.Execute(func() error { return errTest })
	}
	time.Sleep(20 * time.Millisecond)

	cb.Execute(func() error { return errTest })

	err := cb.Execute(func() error { return nil })
	if !errors.Is(err, circuitbreaker.ErrOpen) {
		t.Errorf("expected ErrOpen after half-open failure, got %v", err)
	}
}
