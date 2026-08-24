package fire_test

import (
	"testing"

	"tunnelops/internal/audit"
	"tunnelops/internal/fan"
	"tunnelops/internal/fire"
	"tunnelops/internal/lane"
	"tunnelops/internal/ns"
	"tunnelops/internal/store"
)

func TestAlarmConfirmClearHappyPath(t *testing.T) {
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
	_ = lanes.Register(lane.Indicator{ID: "i1", ZoneID: "z1", State: lane.StateGreen})
	_ = lanes.Register(lane.Indicator{ID: "i2", ZoneID: "z2", State: lane.StateGreen})
	zoneMap := ns.NewZoneMap(tunnel)
	resolver := fire.NewZoneResolver(zoneMap)
	detectors := fire.NewDetectorRegistry(st)
	svc := fire.NewService(st, resolver, fans, lanes, a, detectors)

	zone, err := svc.RegisterDetector(fire.Detector{ID: "d1", Name: "探测器1", Meter: 50})
	if err != nil {
		t.Fatal(err)
	}
	if zone != "z1" {
		t.Fatalf("zone = %s", zone)
	}
	if _, err := svc.ReportAlarm("d1"); err != nil {
		t.Fatal(err)
	}
	plan, err := svc.Confirm("z1")
	if err != nil {
		t.Fatal(err)
	}
	if plan.ZoneID != "z1" {
		t.Fatalf("plan zone = %s", plan.ZoneID)
	}
	blocked, err := lanes.Get("z1")
	if err != nil {
		t.Fatal(err)
	}
	if blocked.State != lane.StateRed {
		t.Fatalf("blocked lane = %s", blocked.State)
	}
	other, err := lanes.Get("z2")
	if err != nil {
		t.Fatal(err)
	}
	if other.State != lane.StateGreen {
		t.Fatalf("other lane = %s", other.State)
	}
	if err := svc.Clear("z1"); err != nil {
		t.Fatal(err)
	}
	after, err := lanes.Get("z1")
	if err != nil {
		t.Fatal(err)
	}
	if after.State != lane.StateRed {
		t.Fatalf("cleared lane must stay red, got %s", after.State)
	}
	zones := svc.LinkageZones()
	for _, z := range zones {
		if z == "z1" {
			t.Fatal("z1 linkage must be off after clear")
		}
	}
}
