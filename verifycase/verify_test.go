package verifycase

import (
	"testing"
	"time"

	"tunnelops/internal/audit"
	"tunnelops/internal/co"
	"tunnelops/internal/light"
	"tunnelops/internal/store"
)

// TestTuLightScheduleNoGap verifies the schedule never leaves a slot unlit at
// a switch boundary.
func TestTuLightScheduleNoGap(t *testing.T) {
	st := store.New(t.TempDir())
	a := audit.NewService(st)
	schedule := light.NewSchedule("s1", "z1", []light.Slot{
		{StartHour: 0, EndHour: 8, Brightness: 40},
		{StartHour: 8, EndHour: 16, Brightness: 85},
		{StartHour: 16, EndHour: 24, Brightness: 60},
	})
	ctrl := light.NewController(st, schedule, co.NewFixedClock(time.Date(2026, 8, 24, 8, 0, 0, 0, time.UTC)), a)
	if err := ctrl.RegisterCircuit(light.Circuit{ID: "c1", GroupID: "g1", ZoneID: "z1", Name: "C1"}); err != nil {
		t.Fatal(err)
	}
	if err := ctrl.RegisterGroup(light.Group{ID: "g1", ZoneID: "z1", Name: "G1", CircuitIDs: []string{"c1"}}); err != nil {
		t.Fatal(err)
	}
	if err := ctrl.Apply(); err != nil {
		t.Fatalf("schedule boundary must still light the tunnel: %v", err)
	}
	brightness, err := ctrl.GroupBrightness("z1")
	if err != nil {
		t.Fatal(err)
	}
	if brightness <= 0 {
		t.Fatalf("tunnel must stay lit across the switch, brightness=%d", brightness)
	}
}
