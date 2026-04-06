package postgres

import (
	"context"
	"fmt"
	"pulse/internal/domain"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type StatsRepository struct {
	db *pgxpool.Pool
}

func NewStatsRepository(db *pgxpool.Pool) *StatsRepository {
	return &StatsRepository{db: db}
}

func (sr *StatsRepository) Upsert(ctx context.Context, stats domain.SourceStats) error {
	_, err := sr.db.Exec(ctx, `
	INSERT INTO source_stats(source, window_start, total_events, error_count, average_latency)
	VALUES($1, $2, $3, $4, $5)
	ON CONFLICT (source, window_start) DO UPDATE SET
		total_events = source_stats.total_events + EXCLUDED.total_events,
		error_count = source_stats.error_count + EXCLUDED.error_count,
		average_latency =
		CASE
			WHEN source_stats.average_latency IS NULL THEN EXCLUDED.average_latency
			WHEN EXCLUDED.average_latency IS NULL THEN source_stats.average_latency
			ELSE (source_stats.average_latency * source_stats.total_events + EXCLUDED.average_latency * EXCLUDED.total_events)
			     / (source_stats.total_events + EXCLUDED.total_events)
		END
	`, stats.Source, stats.WindowStart, stats.TotalEvents, stats.ErrorCount, stats.AverageLatency)
	if err != nil {
		return fmt.Errorf("upsert source stats: %w", err)
	}

	return nil
}

func (sr *StatsRepository) GetBySource(ctx context.Context, source string, from, to time.Time) ([]domain.SourceStats, error) {
	rows, err := sr.db.Query(ctx, `
		SELECT source, window_start, total_events, error_count, average_latency FROM source_stats
		WHERE source = $1 AND window_start BETWEEN $2 AND $3 ORDER BY window_start
	`, source, from, to)
	if err != nil {
		return nil, fmt.Errorf("query source stats: %w", err)
	}
	defer rows.Close()

	var result []domain.SourceStats
	for rows.Next() {
		var stats domain.SourceStats
		if err := rows.Scan(&stats.Source, &stats.WindowStart, &stats.TotalEvents, &stats.ErrorCount, &stats.AverageLatency); err != nil {
			return nil, fmt.Errorf("scan source stats: %w", err)
		}
		result = append(result, stats)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate source stats: %w", err)
	}

	return result, nil
}

func (sr *StatsRepository) GetSummary(ctx context.Context) ([]domain.SourceStats, error) {
	rows, err := sr.db.Query(ctx, `
		SELECT source, MAX(window_start), SUM(total_events), SUM(error_count), AVG(average_latency) FROM source_stats
		GROUP BY source
	`)
	if err != nil {
		return nil, fmt.Errorf("query summary: %w", err)
	}
	defer rows.Close()

	var result []domain.SourceStats
	for rows.Next() {
		var stats domain.SourceStats
		if err := rows.Scan(&stats.Source, &stats.WindowStart, &stats.TotalEvents, &stats.ErrorCount, &stats.AverageLatency); err != nil {
			return nil, fmt.Errorf("scan summary: %w", err)
		}
		result = append(result, stats)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate summary: %w", err)
	}

	return result, nil
}
