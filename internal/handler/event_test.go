package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"pulse/internal/domain"
	"pulse/internal/handler"
	"pulse/internal/service"
	"pulse/internal/testutil"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func newTestEventHandler(
	repo *testutil.MockEventRepository,
	dedup *testutil.MockDeduplicator,
	producer *testutil.MockEventProducer,
) *handler.EventHandler {
	svc := service.NewEventService(
		slog.Default(),
		repo,
		dedup,
		producer,
		testutil.NoopTracer(),
		testutil.NoopIngestionMetrics(),
	)
	return handler.NewEventHandler(svc, slog.Default())
}

func postEvent(h *handler.EventHandler, body any) *httptest.ResponseRecorder {
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/events", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router := gin.New()
	router.POST("/events", h.Create)
	router.ServeHTTP(w, req)
	return w
}

func TestEventHandler_Create_ValidRequest(t *testing.T) {
	h := newTestEventHandler(
		&testutil.MockEventRepository{},
		&testutil.MockDeduplicator{},
		&testutil.MockEventProducer{},
	)

	w := postEvent(h, map[string]any{
		"source":    "test-service",
		"type":      "request",
		"timestamp": "2024-01-01T00:00:00Z",
	})

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestEventHandler_Create_InvalidJSON(t *testing.T) {
	h := newTestEventHandler(
		&testutil.MockEventRepository{},
		&testutil.MockDeduplicator{},
		&testutil.MockEventProducer{},
	)

	req := httptest.NewRequest(http.MethodPost, "/events", bytes.NewReader([]byte("not json")))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router := gin.New()
	router.POST("/events", h.Create)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestEventHandler_Create_InvalidEventType(t *testing.T) {
	h := newTestEventHandler(
		&testutil.MockEventRepository{},
		&testutil.MockDeduplicator{},
		&testutil.MockEventProducer{},
	)

	w := postEvent(h, map[string]any{
		"source":    "test-service",
		"type":      "invalid-type",
		"timestamp": "2024-01-01T00:00:00Z",
	})

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestEventHandler_Create_DuplicateEvent(t *testing.T) {
	h := newTestEventHandler(
		&testutil.MockEventRepository{},
		&testutil.MockDeduplicator{
			IsDuplicateFunc: func(_ context.Context, _ string) (bool, error) {
				return true, nil
			},
		},
		&testutil.MockEventProducer{},
	)

	w := postEvent(h, map[string]any{
		"source":    "test-service",
		"type":      "request",
		"timestamp": "2024-01-01T00:00:00Z",
	})

	if w.Code != http.StatusConflict {
		t.Errorf("expected 409, got %d: %s", w.Code, w.Body.String())
	}
}

func TestEventHandler_Create_InternalError(t *testing.T) {
	h := newTestEventHandler(
		&testutil.MockEventRepository{
			SaveFunc: func(_ context.Context, _ domain.Event) error {
				return errors.New("unexpected db failure")
			},
		},
		&testutil.MockDeduplicator{},
		&testutil.MockEventProducer{},
	)

	w := postEvent(h, map[string]any{
		"source":    "test-service",
		"type":      "request",
		"timestamp": "2024-01-01T00:00:00Z",
	})

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d: %s", w.Code, w.Body.String())
	}
}
