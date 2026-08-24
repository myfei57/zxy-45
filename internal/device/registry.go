package device

import (
	"errors"

	"tunnelops/internal/store"
)

var errInvalidTransition = errors.New("device: invalid status transition")

// Registry persists and queries equipment records.
type Registry struct {
	st *store.Store
}

// NewRegistry creates a Registry over the shared Store.
func NewRegistry(st *store.Store) *Registry {
	return &Registry{st: st}
}

func (r *Registry) path(id string) string {
	return "devices/" + id + ".json"
}

// Register persists a device.
func (r *Registry) Register(d Device) error {
	return r.st.WriteJSON(r.path(d.ID), d)
}

// Get returns a device by id.
func (r *Registry) Get(id string) (Device, error) {
	var d Device
	err := r.st.ReadJSON(r.path(id), &d)
	return d, err
}

// List returns all devices.
func (r *Registry) List() ([]Device, error) {
	ids, err := r.st.ListFiles("devices")
	if err != nil {
		return nil, err
	}
	var out []Device
	for _, id := range ids {
		d, err := r.Get(id)
		if err != nil {
			continue
		}
		out = append(out, d)
	}
	return out, nil
}

// ListByZone returns devices inside a zone.
func (r *Registry) ListByZone(zoneID string) ([]Device, error) {
	all, err := r.List()
	if err != nil {
		return nil, err
	}
	var out []Device
	for _, d := range all {
		if d.ZoneID == zoneID {
			out = append(out, d)
		}
	}
	return out, nil
}

// SetStatus changes and persists a device status.
func (r *Registry) SetStatus(id, status string) (Device, error) {
	d, err := r.Get(id)
	if err != nil {
		return Device{}, err
	}
	if !ValidTransition(d.Status, status) {
		return Device{}, errInvalidTransition
	}
	d.Status = status
	if status != StatusFault {
		d.FaultCode = ""
	}
	if err := r.Register(d); err != nil {
		return Device{}, err
	}
	return d, nil
}

// SetFault marks a device faulty with a code.
func (r *Registry) SetFault(id, code string) (Device, error) {
	d, err := r.Get(id)
	if err != nil {
		return Device{}, err
	}
	d.Status = StatusFault
	d.FaultCode = code
	if err := r.Register(d); err != nil {
		return Device{}, err
	}
	return d, nil
}

// CountByKind counts devices of a kind.
func (r *Registry) CountByKind(kind string) (int, error) {
	all, err := r.List()
	if err != nil {
		return 0, err
	}
	n := 0
	for _, d := range all {
		if d.Kind == kind {
			n++
		}
	}
	return n, nil
}
