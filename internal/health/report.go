// Package health aggregates subsystem state for the operations console.
package health

import "time"

// Report is a zone-scoped snapshot of platform health.
type Report struct {
	ZoneID            string    `json:"zone_id"`
	DeviceCount       int       `json:"device_count"`
	FaultCount        int       `json:"fault_count"`
	FanCount          int       `json:"fan_count"`
	RunningFanCount   int       `json:"running_fan_count"`
	FireLinkageActive bool      `json:"fire_linkage_active"`
	QuotaRemaining    int       `json:"quota_remaining"`
	AuditEntries      int       `json:"audit_entries"`
	CollectedAt       time.Time `json:"collected_at"`
}

// NewReport creates an empty zone report.
func NewReport(zoneID string) Report {
	return Report{ZoneID: zoneID, CollectedAt: time.Now()}
}
