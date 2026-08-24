package verifycase

import (
	"testing"

	"tunnelops/internal/co"
	"tunnelops/internal/fan"
)

// TestTuFanFireDirectionWins verifies the fire linkage direction overrides
// the ventilation strategy while a fire is active.
func TestTuFanFireDirectionWins(t *testing.T) {
	strategy := co.NewStrategy(fan.NewArbitrator(), 120, 40)
	dir := strategy.ResolveDirection(200, true, fan.DirectionReverse)
	if dir != fan.DirectionReverse {
		t.Fatalf("fire direction must win during a fire, got %s", dir)
	}
}
