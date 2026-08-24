package light

import "time"

// Slot is one lighting interval of a schedule.
type Slot struct {
	StartHour  int      `json:"start_hour"`
	EndHour    int      `json:"end_hour"`
	Brightness int      `json:"brightness"`
	CircuitIDs []string `json:"circuit_ids"`
}

// Schedule maps hours of the day to lighting slots for a zone.
type Schedule struct {
	ID     string `json:"id"`
	ZoneID string `json:"zone_id"`
	Slots  []Slot `json:"slots"`
}

// NewSchedule creates a schedule.
func NewSchedule(id, zoneID string, slots []Slot) *Schedule {
	return &Schedule{ID: id, ZoneID: zoneID, Slots: slots}
}

// SlotFor returns the active slot for an instant. Every hour of the day must
// fall into exactly one slot so the tunnel never goes dark at a switch.
func (s *Schedule) SlotFor(t time.Time) (Slot, bool) {
	hour := t.Hour()
	for _, slot := range s.Slots {
		if hour >= slot.StartHour && hour < slot.EndHour {
			return slot, true
		}
	}
	return Slot{}, false
}
