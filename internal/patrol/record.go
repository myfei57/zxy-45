// Package patrol records tunnel inspection rounds.
package patrol

import "time"

// Patrol statuses.
const (
	StatusOngoing  = "ongoing"
	StatusFinished = "finished"
)

// Record is one inspection round.
type Record struct {
	ID         string    `json:"id"`
	ZoneID     string    `json:"zone_id"`
	Inspector  string    `json:"inspector"`
	Status     string    `json:"status"`
	StartedAt  time.Time `json:"started_at"`
	FinishedAt time.Time `json:"finished_at,omitempty"`
	Findings   []string  `json:"findings"`
}
