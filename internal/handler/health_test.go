package handler_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"pulse/internal/handler"
)

func TestHealthHandler_Live(t *testing.T) {
	h := handler.NewHealthHandler(nil)

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	w := httptest.NewRecorder()
	h.Live(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestHealthHandler_Ready_AllPassing(t *testing.T) {
	h := handler.NewHealthHandler(map[string]func(context.Context) error{
		"db":    func(_ context.Context) error { return nil },
		"cache": func(_ context.Context) error { return nil },
	})

	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	w := httptest.NewRecorder()
	h.Ready(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestHealthHandler_Ready_OneFailing(t *testing.T) {
	h := handler.NewHealthHandler(map[string]func(context.Context) error{
		"db":    func(_ context.Context) error { return nil },
		"cache": func(_ context.Context) error { return errors.New("connection refused") },
	})

	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	w := httptest.NewRecorder()
	h.Ready(w, req)

	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("expected 503, got %d: %s", w.Code, w.Body.String())
	}
}

func TestHealthHandler_Ready_AllFailing(t *testing.T) {
	h := handler.NewHealthHandler(map[string]func(context.Context) error{
		"db":    func(_ context.Context) error { return errors.New("timeout") },
		"cache": func(_ context.Context) error { return errors.New("timeout") },
	})

	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	w := httptest.NewRecorder()
	h.Ready(w, req)

	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("expected 503, got %d", w.Code)
	}
}

func TestHealthHandler_Ready_NoChecks(t *testing.T) {
	h := handler.NewHealthHandler(map[string]func(context.Context) error{})

	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	w := httptest.NewRecorder()
	h.Ready(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200 with no checks, got %d", w.Code)
	}
}
