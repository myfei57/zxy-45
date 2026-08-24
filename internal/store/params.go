package store

import "time"

// Calibration describes the linear conversion applied to raw CO samples.
type Calibration struct {
	Slope     float64   `json:"slope"`
	Offset    float64   `json:"offset"`
	Version   int       `json:"version"`
	UpdatedAt time.Time `json:"updated_at"`
}

// DefaultCalibration returns slope 1 / offset 0 with version 1.
func DefaultCalibration() Calibration {
	return Calibration{Slope: 1, Offset: 0, Version: 1, UpdatedAt: time.Now()}
}

// ParamsStore persists per-zone calibration parameters.
type ParamsStore struct {
	st *Store
}

// NewParamsStore creates a ParamsStore over the shared Store.
func NewParamsStore(st *Store) *ParamsStore {
	return &ParamsStore{st: st}
}

func (p *ParamsStore) path(zoneID string) string {
	return "co/calibration/" + zoneID + ".json"
}

// Save persists the calibration for a zone.
func (p *ParamsStore) Save(zoneID string, cal Calibration) error {
	return p.st.WriteJSON(p.path(zoneID), cal)
}

// Load returns the calibration for a zone; missing records yield the default.
func (p *ParamsStore) Load(zoneID string) (Calibration, error) {
	var cal Calibration
	err := p.st.ReadJSON(p.path(zoneID), &cal)
	if err == ErrNotFound {
		return DefaultCalibration(), nil
	}
	if err != nil {
		return Calibration{}, err
	}
	return cal, nil
}
