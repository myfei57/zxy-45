// Package co handles CO/VI detection, calibration and ventilation strategy.
package co

import (
	"time"

	"tunnelops/internal/store"
)

// Sensor is one CO/VI detector.
type Sensor struct {
	ID          string    `json:"id"`
	ZoneID      string    `json:"zone_id"`
	Model       string    `json:"model"`
	InstalledAt time.Time `json:"installed_at"`
}

// SensorRegistry persists CO sensors.
type SensorRegistry struct {
	st *store.Store
}

// NewSensorRegistry creates a SensorRegistry.
func NewSensorRegistry(st *store.Store) *SensorRegistry {
	return &SensorRegistry{st: st}
}

func (r *SensorRegistry) path(id string) string {
	return "co/sensors/" + id + ".json"
}

// Register persists a sensor.
func (r *SensorRegistry) Register(s Sensor) error {
	return r.st.WriteJSON(r.path(s.ID), s)
}

// Get returns a sensor by id.
func (r *SensorRegistry) Get(id string) (Sensor, error) {
	var s Sensor
	err := r.st.ReadJSON(r.path(id), &s)
	return s, err
}

// ListByZone returns the sensors of a zone.
func (r *SensorRegistry) ListByZone(zoneID string) ([]Sensor, error) {
	ids, err := r.st.ListFiles("co/sensors")
	if err != nil {
		return nil, err
	}
	var out []Sensor
	for _, id := range ids {
		s, err := r.Get(id)
		if err != nil {
			continue
		}
		if s.ZoneID == zoneID {
			out = append(out, s)
		}
	}
	return out, nil
}
