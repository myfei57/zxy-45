package co

import (
	"tunnelops/internal/fan"
	"tunnelops/internal/store"
)

// Evaluator converts raw samples with the latest calibration and triggers the
// ventilation cascade when the strategy asks for it.
type Evaluator struct {
	params   *store.ParamsStore
	strategy *Strategy
	cascade  *fan.Cascade
	fans     *fan.Controller
	sampler  *Sampler
}

// NewEvaluator wires the evaluator.
func NewEvaluator(params *store.ParamsStore, strategy *Strategy, cascade *fan.Cascade, fans *fan.Controller, sampler *Sampler) *Evaluator {
	return &Evaluator{
		params: params, strategy: strategy, cascade: cascade, fans: fans, sampler: sampler,
	}
}

// Evaluate converts a raw reading using the zone's latest calibration.
func (e *Evaluator) Evaluate(zoneID string, raw RawSample) (float64, error) {
	cal, err := e.params.Load(zoneID)
	if err != nil {
		return 0, err
	}
	return cal.Slope*raw.Raw + cal.Offset, nil
}

// TriggerVentilation starts the zone fan cascade in strategy order based on
// the latest persisted concentration.
func (e *Evaluator) TriggerVentilation(zoneID string) (int, error) {
	latest, err := e.sampler.Latest(zoneID)
	if err != nil {
		return 0, err
	}
	concentration, err := e.Evaluate(zoneID, RawSample{Raw: latest.Raw, At: latest.At})
	if err != nil {
		return 0, err
	}
	fansInZone, err := e.fans.ListByZone(zoneID)
	if err != nil {
		return 0, err
	}
	ids := make([]string, 0, len(fansInZone))
	for _, f := range fansInZone {
		ids = append(ids, f.ID)
	}
	ordered := e.strategy.PlanFans(concentration, ids)
	return e.cascade.Run(ordered)
}
