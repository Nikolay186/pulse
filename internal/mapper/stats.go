package mapper

import (
	"pulse/internal/domain"
	"pulse/pkg/proto"

	"google.golang.org/protobuf/types/known/timestamppb"
)

func SourceStatsFromGRPC(grpcStats *proto.SourceStats) domain.SourceStats {
	return domain.SourceStats{
		Source:         grpcStats.Source,
		WindowStart:    grpcStats.WindowStart.AsTime(),
		TotalEvents:    int(grpcStats.TotalEvents),
		ErrorCount:     int(grpcStats.ErrorCount),
		AverageLatency: grpcStats.AverageLatency,
	}
}

func SourceStatToProto(stat domain.SourceStats) *proto.SourceStats {
	return &proto.SourceStats{
		Source:         stat.Source,
		WindowStart:    timestamppb.New(stat.WindowStart),
		TotalEvents:    int32(stat.TotalEvents),
		ErrorCount:     int32(stat.ErrorCount),
		AverageLatency: stat.AverageLatency,
	}
}

func SourceStatsToProto(stats []domain.SourceStats) []*proto.SourceStats {
	result := make([]*proto.SourceStats, len(stats))
	for i, stat := range stats {
		result[i] = SourceStatToProto(stat)
	}
	return result
}
