package service

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"pulse/internal/domain"
	"sync/atomic"
	"time"
)

var (
	sources   = []string{"payment-service", "auth-service", "api-gateway", "user-service"}
	methods   = []string{"GET", "POST", "PUT", "DELETE"}
	endpoints = []string{"/users", "/payments", "/auth/login", "/orders", "/products"}
	regions   = []string{"us-east-1", "eu-west-1", "ap-southeast-1"}
)

type EventGeneratorService struct {
	logger     *slog.Logger
	httpClient *http.Client
	serviceUrl string
	isEnabled  atomic.Bool
	withDelay  bool
}

func NewEventGeneratorService(logger *slog.Logger, httpClient *http.Client, serviceUrl string, withDelay bool) *EventGeneratorService {
	return &EventGeneratorService{logger: logger, httpClient: httpClient, serviceUrl: serviceUrl, withDelay: withDelay}
}

func (egs *EventGeneratorService) Start() {
	egs.isEnabled.Store(true)
}

func (egs *EventGeneratorService) Stop() {
	egs.isEnabled.Store(false)
}

func (egs *EventGeneratorService) GenerateAndSend(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			egs.logger.Info("event generator stopping")
			return
		default:
		}

		if !egs.isEnabled.Load() {
			time.Sleep(500 * time.Millisecond)
			continue
		}

		event := randomEvent()
		body, err := json.Marshal(event)
		if err != nil {
			egs.logger.Error("failed to marshal event", "error", err)
			continue
		}

		response, err := egs.httpClient.Post(egs.serviceUrl, "application/json", bytes.NewReader(body))
		if err != nil {
			egs.logger.Error("failed to send event", "error", err)
			time.Sleep(time.Second)
			continue
		}
		response.Body.Close()

		egs.logger.Info("sent event", "source", event.Source, "type", event.Type)
		if egs.withDelay {
			time.Sleep(1 * time.Millisecond)
		}
	}
}

func randomEvent() domain.Event {
	eventTypes := []domain.EventType{
		domain.EventTypeRequest,
		domain.EventTypeAuth,
		domain.EventTypePayment,
		domain.EventTypeError,
	}

	return domain.Event{
		Source:    sources[rand.IntN(len(sources))],
		Type:      eventTypes[rand.IntN(len(eventTypes))],
		Timestamp: time.Now().UTC(),
		Payload: map[string]any{
			"latency": rand.IntN(500) + 10,
			"http": map[string]any{
				"method":   methods[rand.IntN(len(methods))],
				"endpoint": endpoints[rand.IntN(len(endpoints))],
				"status":   randomStatus(),
			},
			"meta": map[string]any{
				"region":  regions[rand.IntN(len(regions))],
				"user_id": rand.IntN(1_000_000_000),
			},
		},
	}
}

func randomStatus() int {
	if rand.IntN(3) == 0 {
		return 500
	}

	return 200
}
