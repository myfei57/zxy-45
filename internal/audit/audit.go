// Package audit records a time-ordered trail of control and patrol actions.
package audit

import "time"

// Entry is one immutable audit record.
type Entry struct {
	ID     string    `json:"id"`
	At     time.Time `json:"at"`
	Source string    `json:"source"`
	ZoneID string    `json:"zone_id"`
	Action string    `json:"action"`
	Detail string    `json:"detail"`
}

// Audit sources.
const (
	SourceDevice = "device"
	SourceFan    = "fan"
	SourceFire   = "fire"
	SourceLane   = "lane"
	SourceLight  = "light"
	SourcePatrol = "patrol"
	SourceCo     = "co"
	SourceQuota  = "quota"
)
