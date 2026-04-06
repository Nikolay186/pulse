package grpc

import (
	"fmt"
	"pulse/pkg/proto"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func NewQueryServiceClient(address string) (proto.StatsServiceClient, *grpc.ClientConn, error) {
	connection, err := grpc.NewClient(address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithStatsHandler(otelgrpc.NewClientHandler()),
	)
	if err != nil {
		return nil, nil, fmt.Errorf("connect to query-service: %w", err)
	}

	return proto.NewStatsServiceClient(connection), connection, nil
}
