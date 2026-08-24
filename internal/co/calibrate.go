package co

import (
	"time"

	"tunnelops/internal/store"
)

// Calibrator computes and persists new calibration parameters for a zone.
type Calibrator struct {
	params *store.ParamsStore
}

// NewCalibrator wires the calibrator.
func NewCalibrator(params *store.ParamsStore) *Calibrator {
	return &Calibrator{params: params}
}

// Calibrate loads the current parameters, applies a new slope/offset and
// persists the next version so later evaluations use the fresh values.
func (c *Calibrator) Calibrate(zoneID string, slope, offset float64) (store.Calibration, error) {
	current, err := c.params.Load(zoneID)
	if err != nil {
		return store.Calibration{}, err
	}
	next := store.Calibration{
		Slope:     slope,
		Offset:    offset,
		Version:   current.Version + 1,
		UpdatedAt: time.Now(),
	}
	if err := c.params.Save(zoneID, current); err != nil {
		return store.Calibration{}, err
	}
	return next, nil
}
