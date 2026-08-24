// Package fan controls jet fans: direction, cascade start and command replay.
package fan

import (
	"errors"
	"time"

	"tunnelops/internal/audit"
	"tunnelops/internal/store"
)

// Fan states.
const (
	StateStopped = "stopped"
	StateForward = "forward"
	StateReverse = "reverse"
)

// Fan is one jet fan.
type Fan struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	ZoneID    string    `json:"zone_id"`
	State     string    `json:"state"`
	Fault     bool      `json:"fault"`
	UpdatedAt time.Time `json:"updated_at"`
}

// NewFan creates a stopped fan.
func NewFan(id, name, zoneID string) Fan {
	return Fan{ID: id, Name: name, ZoneID: zoneID, State: StateStopped, UpdatedAt: time.Now()}
}

// ErrFanFault is returned when a command targets a faulty fan.
var ErrFanFault = errors.New("fan: fan is faulty")

// Controller owns the fan registry and applies control commands.
type Controller struct {
	st      *store.Store
	records *store.RecordStore
	audit   *audit.Service
}

// NewController creates a Controller over the shared Store.
func NewController(st *store.Store, a *audit.Service) *Controller {
	return &Controller{st: st, records: store.NewRecordStore(st), audit: a}
}

func (c *Controller) path(id string) string {
	return "fan/devices/" + id + ".json"
}

// Register persists a fan.
func (c *Controller) Register(f Fan) error {
	return c.st.WriteJSON(c.path(f.ID), f)
}

// Get returns a fan by id.
func (c *Controller) Get(id string) (Fan, error) {
	var f Fan
	err := c.st.ReadJSON(c.path(id), &f)
	return f, err
}

// ListAll returns every registered fan.
func (c *Controller) ListAll() ([]Fan, error) {
	ids, err := c.st.ListFiles("fan/devices")
	if err != nil {
		return nil, err
	}
	var out []Fan
	for _, id := range ids {
		f, err := c.Get(id)
		if err != nil {
			continue
		}
		out = append(out, f)
	}
	return out, nil
}

// ListByZone returns the fans of a zone in registration order.
func (c *Controller) ListByZone(zoneID string) ([]Fan, error) {
	all, err := c.ListAll()
	if err != nil {
		return nil, err
	}
	var out []Fan
	for _, f := range all {
		if f.ZoneID == zoneID {
			out = append(out, f)
		}
	}
	return out, nil
}

// Start runs a fan in the forward direction.
func (c *Controller) Start(id string) error {
	f, err := c.Get(id)
	if err != nil {
		return err
	}
	if f.Fault {
		return ErrFanFault
	}
	f.State = StateForward
	f.UpdatedAt = time.Now()
	if err := c.Register(f); err != nil {
		return err
	}
	_, err = c.audit.Record(audit.SourceFan, f.ZoneID, "start", f.ID)
	return err
}

// Stop halts a fan.
func (c *Controller) Stop(id string) error {
	f, err := c.Get(id)
	if err != nil {
		return err
	}
	f.State = StateStopped
	f.UpdatedAt = time.Now()
	if err := c.Register(f); err != nil {
		return err
	}
	_, err = c.audit.Record(audit.SourceFan, f.ZoneID, "stop", f.ID)
	return err
}

// MarkFault flags a fan as faulty so Start refuses it.
func (c *Controller) MarkFault(id string) error {
	f, err := c.Get(id)
	if err != nil {
		return err
	}
	f.Fault = true
	f.UpdatedAt = time.Now()
	if err := c.Register(f); err != nil {
		return err
	}
	_, err = c.audit.Record(audit.SourceFan, f.ZoneID, "fault", f.ID)
	return err
}

// ClearFault clears the fault flag of a fan.
func (c *Controller) ClearFault(id string) error {
	f, err := c.Get(id)
	if err != nil {
		return err
	}
	f.Fault = false
	f.UpdatedAt = time.Now()
	if err := c.Register(f); err != nil {
		return err
	}
	_, err = c.audit.Record(audit.SourceFan, f.ZoneID, "fault-clear", f.ID)
	return err
}

// StateOf returns the current state of a fan.
func (c *Controller) StateOf(id string) (string, error) {
	f, err := c.Get(id)
	return f.State, err
}
