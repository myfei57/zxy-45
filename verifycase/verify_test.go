package verifycase

import (
	"testing"
	"time"

	"tunnelops/internal/audit"
	"tunnelops/internal/fan"
	"tunnelops/internal/fire"
	"tunnelops/internal/lane"
	"tunnelops/internal/ns"
	"tunnelops/internal/store"
)

// TestTuLaneBlockedFirst verifies the blocked lane turns red before the other
// lanes are released during a fire sequence.
func TestTuLaneBlockedFirst(t *testing.T) {
	st := store.New(t.TempDir())
	a := audit.NewService(st)
	lanes := lane.NewController(st, a)
	fans := fan.NewController(st, a)
	tunnel := ns.NewTunnel("t1", "test tunnel")
	if err := tunnel.AddZone("z1", "进口段", 0, 100); err != nil {
		t.Fatal(err)
	}
	if err := tunnel.AddZone("z2", "中段", 100, 200); err != nil {
		t.Fatal(err)
	}
	if err := lanes.Register(lane.Indicator{ID: "i1", ZoneID: "z1", State: lane.StateGreen}); err != nil {
		t.Fatal(err)
	}
	if err := lanes.Register(lane.Indicator{ID: "i2", ZoneID: "z2", State: lane.StateGreen}); err != nil {
		t.Fatal(err)
	}
	zoneMap := ns.NewZoneMap(tunnel)
	if err := zoneMap.Attach("d2", 150); err != nil {
		t.Fatal(err)
	}
	resolver := fire.NewZoneResolver(zoneMap)
	detectors := fire.NewDetectorRegistry(st)
	svc := fire.NewService(st, resolver, fans, lanes, a, detectors)
	if _, err := svc.ReportAlarm("d2"); err != nil {
		t.Fatal(err)
	}
	before := time.Now()
	if _, err := svc.Confirm("z2"); err != nil {
		t.Fatal(err)
	}
	after := time.Now()
	entries, err := a.Between(before, after)
	if err != nil {
		t.Fatal(err)
	}
	var laneUpdates []audit.Entry
	for _, e := range entries {
		if e.Source == audit.SourceLane && e.Action == "set-state" {
			laneUpdates = append(laneUpdates, e)
		}
	}
	if len(laneUpdates) == 0 {
		t.Fatal("no lane updates recorded during the sequence")
	}
	first := laneUpdates[0]
	if first.ZoneID != "z2" || first.Detail != lane.StateRed {
		t.Fatalf("blocked lane must go red first, got zone=%s state=%s", first.ZoneID, first.Detail)
	}
}
