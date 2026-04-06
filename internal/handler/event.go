package handler

import (
	"log/slog"
	"net/http"
	"pulse/internal/domain"
	"pulse/internal/service"

	"github.com/gin-gonic/gin"
)

type EventHandler struct {
	eventService *service.EventService
	logger       *slog.Logger
}

func NewEventHandler(es *service.EventService, logger *slog.Logger) *EventHandler {
	return &EventHandler{eventService: es, logger: logger}
}

func (handler *EventHandler) Create(ctx *gin.Context) {
	var request domain.Event
	if err := ctx.ShouldBindBodyWithJSON(&request); err != nil {
		handler.logger.Error("error on binding request body", "error", err.Error())

		errStatus, errMsg := domainErrorToHTTP(domain.ErrInvalidInput)
		ctx.JSON(errStatus, gin.H{"error": errMsg})
		return
	}

	if !request.Type.IsValid() {
		handler.logger.Error("invalid event type", "type", request.Type)

		errStatus, errMsg := domainErrorToHTTP(domain.ErrInvalidInput)
		ctx.JSON(errStatus, gin.H{"error": errMsg})
		return
	}

	event, err := handler.eventService.Create(ctx.Request.Context(), request)
	if err != nil {
		errStatus, errMsg := domainErrorToHTTP(err)

		handler.logger.Error("error creating event", "error", err.Error())
		ctx.JSON(errStatus, gin.H{"error": errMsg})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"status": "ok", "id": event.ID})
}
