// Package light controls lighting groups, circuits and schedules.
package light

import (
	"errors"
	"time"

	"tunnelops/internal/audit"
	"tunnelops/internal/co"
	"tunnelops/internal/store"
)

// Circuit states.
const (
	CircuitOn  = "on"
	CircuitOff = "off"
)

// Circuit is one lighting circuit inside a group.
type Circuit struct {
	ID      string `json:"id"`
	GroupID string `json:"group_id"`
	ZoneID  string `json:"zone_id"`
	Name    string `json:"name"`
}

// Group is a set of circuits controlled together.
type Group struct {
	ID         string   `json:"id"`
	ZoneID     string   `json:"zone_id"`
	Name       string   `json:"name"`
	CircuitIDs []string `json:"circuit_ids"`
}

// Controller applies lighting schedules to groups and circuits.
type Controller struct {
	st       *store.Store
	groups   *store.RecordStore
	circuits *store.CircuitStore
	schedule *Schedule
	clock    co.Clock
	audit    *audit.Service
}

// NewController wires the lighting controller.
func NewController(st *store.Store, schedule *Schedule, clock co.Clock, a *audit.Service) *Controller {
	return &Controller{
		st:       st,
		groups:   store.NewRecordStore(st),
		circuits: store.NewCircuitStore(st),
		schedule: schedule,
		clock:    clock,
		audit:    a,
	}
}

// RegisterGroup persists a lighting group.
func (c *Controller) RegisterGroup(g Group) error {
	return c.groups.Save("light-group", g.ID, g)
}

// RegisterCircuit persists a circuit and turns it on.
func (c *Controller) RegisterCircuit(circ Circuit) error {
	return c.circuits.SaveState(store.CircuitState{
		CircuitID: circ.ID,
		GroupID:   circ.GroupID,
		ZoneID:    circ.ZoneID,
		State:     CircuitOn,
		UpdatedAt: time.Now(),
	})
}

// ListGroups returns the lighting groups of a zone.
func (c *Controller) ListGroups(zoneID string) ([]Group, error) {
	ids, err := c.groups.List("light-group")
	if err != nil {
		return nil, err
	}
	var out []Group
	for _, id := range ids {
		var g Group
		if err := c.groups.Load("light-group", id, &g); err != nil {
			continue
		}
		if zoneID == "" || g.ZoneID == zoneID {
			out = append(out, g)
		}
	}
	return out, nil
}

// Apply applies the schedule at the current clock time.
func (c *Controller) Apply() error {
	return c.ApplyAt(c.clock.Now())
}

// ApplyAt applies the schedule for a concrete instant.
func (c *Controller) ApplyAt(t time.Time) error {
	slot, ok := c.schedule.SlotFor(t)
	if !ok {
		return errors.New("light: no active slot at " + t.Format("15:04"))
	}
	groups, err := c.ListGroups("")
	if err != nil {
		return err
	}
	for _, g := range groups {
		if err := c.applyGroup(g, slot); err != nil {
			return err
		}
	}
	_, err = c.audit.Record(audit.SourceLight, "", "apply", t.Format("15:04"))
	return err
}

// GroupBrightness returns the current brightness of a zone.
func (c *Controller) GroupBrightness(zoneID string) (int, error) {
	states, err := c.circuits.ListStates(zoneID)
	if err != nil {
		return 0, err
	}
	brightness := 0
	for _, state := range states {
		if state.State == CircuitOn && state.Brightness > brightness {
			brightness = state.Brightness
		}
	}
	return brightness, nil
}
