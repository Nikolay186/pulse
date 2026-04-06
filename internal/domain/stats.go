package domain

import "time"

type SourceStats struct {
	Source         string
	WindowStart    time.Time
	TotalEvents    int
	ErrorCount     int
	AverageLatency *float64
}
