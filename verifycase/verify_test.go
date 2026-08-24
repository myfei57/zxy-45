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

// TestTuFanDirectionAfterRecordDurable verifies a fan never switches until its
// direction record is durably written.
func TestTuFanDirectionAfterRecordDurable(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "records"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "records", "fan-direction"), []byte("block"), 0o644); err != nil {
		t.Fatal(err)
	}
	st := store.New(dir)
	a := audit.NewService(st)
	lanes := lane.NewController(st, a)
	fans := fan.NewController(st, a)
	if err := fans.Register(fan.NewFan("f1", "1号射流风机", "z1")); err != nil {
		t.Fatal(err)
	}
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
		t.Fatal("confirm must fail when the direction record cannot be written")
	}
	state, err := fans.StateOf("f1")
	if err != nil {
		t.Fatal(err)
	}
	if state != fan.StateStopped {
		t.Fatalf("fan must stay stopped when the record is not durable, got %s", state)
	}
}
