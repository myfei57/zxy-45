package fan

import (
	"sort"
	"time"

	"github.com/google/uuid"
)

// DirectionRecord is the durable evidence of a fan direction change.
type DirectionRecord struct {
	ID     string    `json:"id"`
	FanID  string    `json:"fan_id"`
	ZoneID string    `json:"zone_id"`
	From   string    `json:"from"`
	To     string    `json:"to"`
	At     time.Time `json:"at"`
}

func timeNow() time.Time { return time.Now() }

// RecordDirection persists a direction change before it is applied.
func (c *Controller) RecordDirection(fanID, from, to string) (DirectionRecord, error) {
	rec := DirectionRecord{
		ID:     uuid.NewString(),
		FanID:  fanID,
		ZoneID: "",
		From:   from,
		To:     to,
		At:     time.Now(),
	}
	f, err := c.Get(fanID)
	if err == nil {
		rec.ZoneID = f.ZoneID
	}
	if err := c.records.Save("fan-direction", rec.ID, rec); err != nil {
		return DirectionRecord{}, err
	}
	return rec, nil
}

// RecentDirections returns the most recent direction records of a zone.
func (c *Controller) RecentDirections(zoneID string, limit int) ([]DirectionRecord, error) {
	ids, err := c.records.List("fan-direction")
	if err != nil {
		return nil, err
	}
	var all []DirectionRecord
	for _, id := range ids {
		var rec DirectionRecord
		if err := c.records.Load("fan-direction", id, &rec); err != nil {
			continue
		}
		if rec.ZoneID == zoneID {
			all = append(all, rec)
		}
	}
	sort.Slice(all, func(i, j int) bool { return all[j].At.Before(all[i].At) })
	if limit > 0 && len(all) > limit {
		all = all[:limit]
	}
	return all, nil
}
