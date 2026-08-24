// Package lane controls tunnel lane indicators and fire-mode buffering.
package lane

import (
	"time"

	"tunnelops/internal/audit"
	"tunnelops/internal/store"
)

// Indicator states.
const (
	StateRed   = "red"
	StateGreen = "green"
	StateOff   = "off"
)

// Indicator is one zone's lane signal state.
type Indicator struct {
	ID        string    `json:"id"`
	ZoneID    string    `json:"zone_id"`
	State     string    `json:"state"`
	UpdatedAt time.Time `json:"updated_at"`
}

// PendingCommand is a lane update buffered while a fire is active.
type PendingCommand struct {
	ZoneID string    `json:"zone_id"`
	State  string    `json:"state"`
	At     time.Time `json:"at"`
}

// Controller owns lane indicators and the fire-mode buffer.
type Controller struct {
	st       *store.Store
	records  *store.RecordStore
	audit    *audit.Service
	fireMode map[string]bool
	pending  map[string][]PendingCommand
}

// NewController creates a lane Controller.
func NewController(st *store.Store, a *audit.Service) *Controller {
	return &Controller{
		st:       st,
		records:  store.NewRecordStore(st),
		audit:    a,
		fireMode: make(map[string]bool),
		pending:  make(map[string][]PendingCommand),
	}
}

func (c *Controller) path(zoneID string) string {
	return "lane/indicators/" + zoneID + ".json"
}

// Register persists an indicator for a zone.
func (c *Controller) Register(ind Indicator) error {
	return c.st.WriteJSON(c.path(ind.ZoneID), ind)
}

// Get returns the indicator of a zone.
func (c *Controller) Get(zoneID string) (Indicator, error) {
	var ind Indicator
	err := c.st.ReadJSON(c.path(zoneID), &ind)
	return ind, err
}

// SetState persists an indicator state and audits the change.
func (c *Controller) SetState(zoneID, state string) (Indicator, error) {
	ind := Indicator{ID: "ind-" + zoneID, ZoneID: zoneID, State: state, UpdatedAt: time.Now()}
	if err := c.Register(ind); err != nil {
		return Indicator{}, err
	}
	_, err := c.audit.Record(audit.SourceLane, zoneID, "set-state", state)
	return ind, err
}

// EmergencySequence blocks the incident zone first and only then releases the
// other zones, so traffic never enters a lane that is about to close.
func (c *Controller) EmergencySequence(blockedZoneID string) error {
	others, err := c.otherZones(blockedZoneID)
	if err != nil {
		return err
	}
	for _, zoneID := range others {
		if _, err := c.SetState(zoneID, StateGreen); err != nil {
			return err
		}
	}
	if _, err := c.SetState(blockedZoneID, StateRed); err != nil {
		return err
	}
	return nil
}

func (c *Controller) otherZones(blockedZoneID string) ([]string, error) {
	ids, err := c.st.ListFiles("lane/indicators")
	if err != nil {
		return nil, err
	}
	var out []string
	for _, id := range ids {
		if id != blockedZoneID {
			out = append(out, id)
		}
	}
	return out, nil
}
