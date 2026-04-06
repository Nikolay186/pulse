package grpc

import (
	"context"
	"pulse/internal/mapper"
	"pulse/internal/service"
	protobuf "pulse/pkg/proto"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type StatsServer struct {
	protobuf.UnimplementedStatsServiceServer
	statsService *service.StatsService
}

func NewStatsServer(ss *service.StatsService) *StatsServer {
	return &StatsServer{statsService: ss}
}

func (statsServer *StatsServer) GetSourceStats(ctx context.Context, request *protobuf.GetSourceStatsRequest) (*protobuf.GetSourceStatsResponse, error) {
	from := request.From.AsTime()
	to := request.To.AsTime()

	stats, err := statsServer.statsService.GetBySource(ctx, request.Source, from, to)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get stats: %v", err)
	}

	return &protobuf.GetSourceStatsResponse{
		Stats: mapper.SourceStatsToProto(stats),
	}, nil
}

func (statsServer *StatsServer) GetSummary(ctx context.Context, _ *protobuf.GetSummaryRequest) (*protobuf.GetSummaryResponse, error) {
	stats, err := statsServer.statsService.GetSummary(ctx)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get summary: %v", err)
	}

	return &protobuf.GetSummaryResponse{
		Stats: mapper.SourceStatsToProto(stats),
	}, nil
}
