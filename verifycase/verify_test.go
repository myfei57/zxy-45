package verifycase

import (
	"os"
	"path/filepath"
	"testing"

	"tunnelops/internal/audit"
	"tunnelops/internal/fan"
	"tunnelops/internal/fire"
	"tunnelops/internal/lane"
	"tunnelops/internal/ns"
	"tunnelops/internal/store"
)

// TestTuFireConfirmAfterPlanDurable verifies a fire is confirmed only after
// its linkage plan is durable.
func TestTuFireConfirmAfterPlanDurable(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "fire"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "fire", "plans"), []byte("block"), 0o644); err != nil {
		t.Fatal(err)
	}
	st := store.New(dir)
	a := audit.NewService(st)
	lanes := lane.NewController(st, a)
	fans := fan.NewController(st, a)
	tunnel := ns.NewTunnel("t1", "test tunnel")
	if err := tunnel.AddZone("z1", "进口段", 0, 100); err != nil {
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
	if _, err := svc.Confirm("z1"); err == nil {
		t.Fatal("confirm must fail when the linkage plan cannot be persisted")
	}
	_, confirmed, err := svc.Confirmed("z1")
	if err != nil {
		t.Fatal(err)
	}
	if confirmed {
		t.Fatal("confirmation must not exist when the plan write failed")
	}
}
