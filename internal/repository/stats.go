package repository

import (
	"context"
	"pulse/internal/domain"
	"time"
)

type StatsRepository interface {
	Upsert(ctx context.Context, event domain.SourceStats) error
	GetBySource(ctx context.Context, source string, from, to time.Time) ([]domain.SourceStats, error)
	GetSummary(ctx context.Context) ([]domain.SourceStats, error)
}
