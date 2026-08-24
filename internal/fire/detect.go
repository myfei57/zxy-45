// Package fire implements fire detection, confirmation and linkage.
package fire

import (
	"time"

	"tunnelops/internal/store"
)

// Detector is one fire detector attached to a tunnel section.
type Detector struct {
	ID     string `json:"id"`
	ZoneID string `json:"zone_id"`
	Name   string `json:"name"`
	Meter  int    `json:"meter"`
}

// DetectorRegistry persists fire detectors.
type DetectorRegistry struct {
	st *store.Store
}

// NewDetectorRegistry creates a DetectorRegistry.
func NewDetectorRegistry(st *store.Store) *DetectorRegistry {
	return &DetectorRegistry{st: st}
}

func (r *DetectorRegistry) path(id string) string {
	return "fire/detectors/" + id + ".json"
}

// Register persists a detector.
func (r *DetectorRegistry) Register(d Detector) error {
	return r.st.WriteJSON(r.path(d.ID), d)
}

// Get returns a detector by id.
func (r *DetectorRegistry) Get(id string) (Detector, error) {
	var d Detector
	err := r.st.ReadJSON(r.path(id), &d)
	return d, err
}

// Alarm is one detector alarm event.
type Alarm struct {
	ID         string    `json:"id"`
	DetectorID string    `json:"detector_id"`
	ZoneID     string    `json:"zone_id"`
	Status     string    `json:"status"`
	At         time.Time `json:"at"`
}
