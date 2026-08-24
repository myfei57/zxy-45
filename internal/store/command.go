package store

import (
	"sort"
	"time"
)

// CommandRecord is the persisted copy of one fan control command.
type CommandRecord struct {
	ID       string    `json:"id"`
	ZoneID   string    `json:"zone_id"`
	TargetID string    `json:"target_id"`
	Action   string    `json:"action"`
	Status   string    `json:"status"`
	Attempts int       `json:"attempts"`
	At       time.Time `json:"at"`
}

// CommandStore persists fan control commands and their execution state.
type CommandStore struct {
	st *Store
}

// NewCommandStore creates a CommandStore over the shared Store.
func NewCommandStore(st *Store) *CommandStore {
	return &CommandStore{st: st}
}

func (c *CommandStore) path(id string) string {
	return "fan/commands/" + id + ".json"
}

// Save persists a command record.
func (c *CommandStore) Save(rec CommandRecord) error {
	return c.st.WriteJSON(c.path(rec.ID), rec)
}

// Load reads one command record.
func (c *CommandStore) Load(id string) (CommandRecord, error) {
	var rec CommandRecord
	err := c.st.ReadJSON(c.path(id), &rec)
	return rec, err
}

// ListByZone returns the command records of a zone in creation order.
func (c *CommandStore) ListByZone(zoneID string) ([]CommandRecord, error) {
	ids, err := c.st.ListFiles("fan/commands")
	if err != nil {
		return nil, err
	}
	var out []CommandRecord
	for _, id := range ids {
		rec, err := c.Load(id)
		if err != nil {
			continue
		}
		if rec.ZoneID == zoneID {
			out = append(out, rec)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].At.Before(out[j].At) })
	return out, nil
}

// Count returns the number of recorded executions of an action in a zone.
func (c *CommandStore) Count(zoneID, action string) (int, error) {
	records, err := c.ListByZone(zoneID)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, rec := range records {
		if rec.Action == action && rec.Status == "executed" {
			n += rec.Attempts
		}
	}
	return n, nil
}
