package light_test

import (
	"testing"
	"time"

	"tunnelops/internal/audit"
	"tunnelops/internal/co"
	"tunnelops/internal/light"
	"tunnelops/internal/store"
)

func TestScheduleAppliesNonBoundaryTime(t *testing.T) {
	st := store.New(t.TempDir())
	a := audit.NewService(st)
	schedule := light.NewSchedule("s1", "z1", []light.Slot{
		{StartHour: 0, EndHour: 8, Brightness: 40},
		{StartHour: 8, EndHour: 16, Brightness: 85},
		{StartHour: 16, EndHour: 24, Brightness: 60},
	})
	ctrl := light.NewController(st, schedule, co.NewFixedClock(time.Date(2026, 8, 24, 10, 0, 0, 0, time.UTC)), a)
	if err := ctrl.RegisterCircuit(light.Circuit{ID: "c1", GroupID: "g1", ZoneID: "z1", Name: "C1"}); err != nil {
		t.Fatal(err)
	}
	if err := ctrl.RegisterGroup(light.Group{ID: "g1", ZoneID: "z1", Name: "G1", CircuitIDs: []string{"c1"}}); err != nil {
		t.Fatal(err)
	}
	if err := ctrl.Apply(); err != nil {
		t.Fatal(err)
	}
	brightness, err := ctrl.GroupBrightness("z1")
	if err != nil {
		t.Fatal(err)
	}
	if brightness != 85 {
		t.Fatalf("brightness = %d", brightness)
	}
}

func TestCircuitToggle(t *testing.T) {
	st := store.New(t.TempDir())
	a := audit.NewService(st)
	schedule := light.NewSchedule("s1", "z1", []light.Slot{
		{StartHour: 0, EndHour: 24, Brightness: 70},
	})
	ctrl := light.NewController(st, schedule, co.NewFixedClock(time.Date(2026, 8, 24, 10, 0, 0, 0, time.UTC)), a)
	if err := ctrl.RegisterCircuit(light.Circuit{ID: "c1", GroupID: "g1", ZoneID: "z1", Name: "C1"}); err != nil {
		t.Fatal(err)
	}
	if err := ctrl.RegisterGroup(light.Group{ID: "g1", ZoneID: "z1", Name: "G1", CircuitIDs: []string{"c1"}}); err != nil {
		t.Fatal(err)
	}
	if err := ctrl.Apply(); err != nil {
		t.Fatal(err)
	}
	if err := ctrl.SetCircuit("c1", light.CircuitOff); err != nil {
		t.Fatal(err)
	}
	brightness, err := ctrl.GroupBrightness("z1")
	if err != nil {
		t.Fatal(err)
	}
	if brightness != 0 {
		t.Fatalf("off circuit must drop brightness, got %d", brightness)
	}
}
