package handler

import (
	"net/http"
	"pulse/internal/service"

	"github.com/gin-gonic/gin"
)

type EventGeneratorHandler struct {
	egService *service.EventGeneratorService
}

func NewEventGeneratorHandler(egs *service.EventGeneratorService) *EventGeneratorHandler {
	return &EventGeneratorHandler{egService: egs}
}

func (egh *EventGeneratorHandler) Start(ctx *gin.Context) {
	egh.egService.Start()

	ctx.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (egh *EventGeneratorHandler) Stop(ctx *gin.Context) {
	egh.egService.Stop()

	ctx.JSON(http.StatusOK, gin.H{"status": "ok"})
}
