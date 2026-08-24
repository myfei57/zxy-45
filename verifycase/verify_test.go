package verifycase

import (
	"testing"
	"time"

	"tunnelops/internal/co"
	"tunnelops/internal/store"
)

// TestTuCoUsesLatestCalibration verifies evaluation follows calibration.
func TestTuCoUsesLatestCalibration(t *testing.T) {
	st := store.New(t.TempDir())
	params := store.NewParamsStore(st)
	calibrator := co.NewCalibrator(params)
	cal, err := calibrator.Calibrate("z1", 2.0, 10.0)
	if err != nil {
		t.Fatal(err)
	}
	if cal.Version != 2 {
		t.Fatalf("calibration version = %d", cal.Version)
	}
	evaluator := co.NewEvaluator(params, nil, nil, nil, nil)
	reading, err := evaluator.Evaluate("z1", co.RawSample{Raw: 100, At: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	if reading != 210 {
		t.Fatalf("reading must follow the new calibration, got %v", reading)
	}
}
