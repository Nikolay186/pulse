package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"pulse/internal/circuitbreaker"
	"pulse/internal/domain"
	"pulse/internal/mapper"
	"pulse/pkg/proto"
	"time"

	"github.com/gin-gonic/gin"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type StatsHandler struct {
	client  proto.StatsServiceClient
	timeout time.Duration
	cb      *circuitbreaker.CircuitBreaker
}

func NewStatsHandler(client proto.StatsServiceClient, timeout time.Duration, logger *slog.Logger) *StatsHandler {
	return &StatsHandler{
		client:  client,
		timeout: timeout,
		cb:      circuitbreaker.New(5, 30*time.Second, logger),
	}
}

func (sh *StatsHandler) GetSummary(ctx *gin.Context) {
	grpcCtx, cancel := context.WithTimeout(ctx.Request.Context(), sh.timeout)
	defer cancel()

	var response *proto.GetSummaryResponse
	err := sh.cb.Execute(func() error {
		var callErr error
		response, callErr = sh.client.GetSummary(grpcCtx, &proto.GetSummaryRequest{})
		return callErr
	})

	if err != nil {
		if errors.Is(err, circuitbreaker.ErrOpen) {
			ctx.JSON(http.StatusServiceUnavailable, gin.H{"error": "service temporarily unavailable"})
			return
		}
		errCode, errMsg := grpcErrorToHTTP(err)
		ctx.JSON(errCode, gin.H{"error": errMsg})
		return
	}

	mappedResult := make([]domain.SourceStats, len(response.Stats))
	for idx, stats := range response.Stats {
		mappedResult[idx] = mapper.SourceStatsFromGRPC(stats)
	}

	ctx.JSON(http.StatusOK, mappedResult)
}

func (sh *StatsHandler) GetBySource(ctx *gin.Context) {
	source := ctx.Param("source")

	from, err := time.Parse(time.RFC3339, ctx.Query("from"))
	if err != nil {
		errCode, errMsg := domainErrorToHTTP(domain.ErrInvalidInput)
		ctx.JSON(errCode, gin.H{"error": errMsg})
		return
	}
	to, err := time.Parse(time.RFC3339, ctx.Query("to"))
	if err != nil {
		errCode, errMsg := domainErrorToHTTP(domain.ErrInvalidInput)
		ctx.JSON(errCode, gin.H{"error": errMsg})
		return
	}

	grpcCtx, cancel := context.WithTimeout(ctx.Request.Context(), sh.timeout)
	defer cancel()

	var response *proto.GetSourceStatsResponse
	err = sh.cb.Execute(func() error {
		var callErr error
		response, callErr = sh.client.GetSourceStats(grpcCtx, &proto.GetSourceStatsRequest{
			Source: source,
			From:   timestamppb.New(from),
			To:     timestamppb.New(to),
		})
		return callErr
	})

	if err != nil {
		if errors.Is(err, circuitbreaker.ErrOpen) {
			ctx.JSON(http.StatusServiceUnavailable, gin.H{"error": "service temporarily unavailable"})
			return
		}
		errCode, errMsg := grpcErrorToHTTP(err)
		ctx.JSON(errCode, gin.H{"error": errMsg})
		return
	}

	mappedResult := make([]domain.SourceStats, len(response.Stats))
	for idx, stats := range response.Stats {
		mappedResult[idx] = mapper.SourceStatsFromGRPC(stats)
	}

	ctx.JSON(http.StatusOK, mappedResult)
}
