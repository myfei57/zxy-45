package fire

import "time"

// LinkagePlan is the durable instruction set for a zone's fire linkage.
type LinkagePlan struct {
	ID         string    `json:"id"`
	ZoneID     string    `json:"zone_id"`
	FanAction  string    `json:"fan_action"`
	LaneAction string    `json:"lane_action"`
	At         time.Time `json:"at"`
}

// NewLinkagePlan creates a plan for a zone.
func NewLinkagePlan(zoneID string) LinkagePlan {
	return LinkagePlan{
		ID:         newID(),
		ZoneID:     zoneID,
		FanAction:  "reverse",
		LaneAction: "block",
		At:         time.Now(),
	}
}
