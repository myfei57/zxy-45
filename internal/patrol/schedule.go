package patrol

import "tunnelops/internal/store"

// Schedule is a recurring inspection appointment for a zone.
type Schedule struct {
	ID        string `json:"id"`
	ZoneID    string `json:"zone_id"`
	Hour      int    `json:"hour"`
	Inspector string `json:"inspector"`
}

// Scheduler persists inspection schedules.
type Scheduler struct {
	st *store.Store
}

// NewScheduler creates a Scheduler.
func NewScheduler(st *store.Store) *Scheduler {
	return &Scheduler{st: st}
}

func (s *Scheduler) path(id string) string {
	return "patrol/schedules/" + id + ".json"
}

// Add persists a schedule.
func (s *Scheduler) Add(sch Schedule) error {
	return s.st.WriteJSON(s.path(sch.ID), sch)
}

// Due returns the schedules of a zone that match the given hour.
func (s *Scheduler) Due(zoneID string, hour int) ([]Schedule, error) {
	ids, err := s.st.ListFiles("patrol/schedules")
	if err != nil {
		return nil, err
	}
	var out []Schedule
	for _, id := range ids {
		var sch Schedule
		if err := s.st.ReadJSON(s.path(id), &sch); err != nil {
			continue
		}
		if sch.ZoneID == zoneID && sch.Hour == hour {
			out = append(out, sch)
		}
	}
	return out, nil
}
