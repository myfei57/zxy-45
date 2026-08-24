package ns

import "testing"

func TestZoneMapInteriorAttribution(t *testing.T) {
	tunnel := NewTunnel("t1", "test tunnel")
	if err := tunnel.AddZone("z1", "进口段", 0, 100); err != nil {
		t.Fatal(err)
	}
	if err := tunnel.AddZone("z2", "中段", 100, 200); err != nil {
		t.Fatal(err)
	}
	m := NewZoneMap(tunnel)
	if err := m.Attach("d1", 50); err != nil {
		t.Fatal(err)
	}
	zone, err := m.ZoneForDetector("d1")
	if err != nil {
		t.Fatal(err)
	}
	if zone != "z1" {
		t.Fatalf("detector at metre 50 must belong to z1, got %s", zone)
	}
	if _, err := m.ZoneForDetector("missing"); err == nil {
		t.Fatal("missing detector must error")
	}
}

func TestAddZoneRejectsOverlap(t *testing.T) {
	tunnel := NewTunnel("t1", "test tunnel")
	if err := tunnel.AddZone("z1", "a", 0, 100); err != nil {
		t.Fatal(err)
	}
	if err := tunnel.AddZone("z2", "b", 50, 150); err == nil {
		t.Fatal("overlapping zone must be rejected")
	}
	if err := tunnel.AddZone("z3", "c", 100, 200); err != nil {
		t.Fatalf("adjacent zone must be accepted: %v", err)
	}
	if tunnel.ZoneCount() != 2 {
		t.Fatalf("zone count = %d", tunnel.ZoneCount())
	}
	if _, ok := tunnel.ZoneByID("z3"); !ok {
		t.Fatal("z3 must be found")
	}
}
