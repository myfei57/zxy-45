package verifycase

import (
	"testing"

	"tunnelops/internal/audit"
	"tunnelops/internal/fan"
	"tunnelops/internal/fire"
	"tunnelops/internal/lane"
	"tunnelops/internal/ns"
	"tunnelops/internal/store"
)

// TestTuNoLaneReplayAfterFireClear verifies fire-period lane commands are not
// replayed after the fire clears.
func TestTuNoLaneReplayAfterFireClear(t *testing.T) {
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
	resolver := fire.NewZoneResolver(zoneMap)
	detectors := fire.NewDetectorRegistry(st)
	svc := fire.NewService(st, resolver, fans, lanes, a, detectors)
	if _, err := svc.RegisterDetector(fire.Detector{ID: "d1", Name: "D1", Meter: 50}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ReportAlarm("d1"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Confirm("z1"); err != nil {
		t.Fatal(err)
	}
	if _, err := lanes.Update("z1", lane.StateGreen); err != nil {
		t.Fatal(err)
	}
	before, err := lanes.Get("z1")
	if err != nil {
		t.Fatal(err)
	}
	if before.State != lane.StateRed {
		t.Fatalf("buffered update must not apply during fire, state=%s", before.State)
	}
	if err := svc.Clear("z1"); err != nil {
		t.Fatal(err)
	}
	after, err := lanes.Get("z1")
	if err != nil {
		t.Fatal(err)
	}
	if after.State != before.State {
		t.Fatalf("fire-period command must not replay after clear, before=%s after=%s", before.State, after.State)
	}
}
