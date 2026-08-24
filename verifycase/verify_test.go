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

// TestTuFireZoneMappingExact verifies a boundary detector triggers only its
// own zone linkage.
func TestTuFireZoneMappingExact(t *testing.T) {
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
	zoneMap := ns.NewZoneMap(tunnel)
	resolver := fire.NewZoneResolver(zoneMap)
	detectors := fire.NewDetectorRegistry(st)
	svc := fire.NewService(st, resolver, fans, lanes, a, detectors)
	zone, err := svc.RegisterDetector(fire.Detector{ID: "d1", Name: "D1", Meter: 100})
	if err != nil {
		t.Fatal(err)
	}
	if zone != "z2" {
		t.Fatalf("boundary detector must belong to z2, got %s", zone)
	}
	alarm, err := svc.ReportAlarm("d1")
	if err != nil {
		t.Fatal(err)
	}
	if alarm.ZoneID != "z2" {
		t.Fatalf("alarm zone = %s", alarm.ZoneID)
	}
	zones := svc.LinkageZones()
	if len(zones) != 1 || zones[0] != "z2" {
		t.Fatalf("only z2 linkage must start, got %v", zones)
	}
}
