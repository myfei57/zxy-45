package co

import "tunnelops/internal/fan"

// Strategy resolves ventilation direction and fan ordering from concentration.
type Strategy struct {
	arbitrator *fan.Arbitrator
	high       float64
	low        float64
}

// NewStrategy creates a ventilation strategy with high/low thresholds.
func NewStrategy(arbitrator *fan.Arbitrator, high, low float64) *Strategy {
	return &Strategy{arbitrator: arbitrator, high: high, low: low}
}

// ResolveDirection returns the fan direction for a concentration, letting the
// fire linkage override normal ventilation while a fire is active.
func (s *Strategy) ResolveDirection(concentration float64, fireActive bool, fireDir fan.Direction) fan.Direction {
	vent := fan.DirectionForward
	if concentration < s.low {
		vent = fan.DirectionStop
	}
	return s.arbitrator.Arbitrate(vent, fireDir, fireActive)
}

// PlanFans orders the fan cascade for a concentration: high readings start
// every fan, low readings start only the leading fan.
func (s *Strategy) PlanFans(concentration float64, fanIDs []string) []string {
	if concentration >= s.high {
		return fanIDs
	}
	if len(fanIDs) > 0 {
		return fanIDs[:1]
	}
	return fanIDs
}
