// Package quota enforces per-zone daily sampling limits.
package quota

// Quota tracks how many samples a zone may consume on a date.
type Quota struct {
	ZoneID     string `json:"zone_id"`
	Date       string `json:"date"`
	DailyLimit int    `json:"daily_limit"`
	Used       int    `json:"used"`
}

// New creates a fresh quota for a zone and date.
func New(zoneID, date string, dailyLimit int) Quota {
	return Quota{ZoneID: zoneID, Date: date, DailyLimit: dailyLimit}
}
