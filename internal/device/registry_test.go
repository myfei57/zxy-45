package device_test

import (
	"testing"

	"tunnelops/internal/device"
	"tunnelops/internal/store"
)

func TestRegistryLifecycle(t *testing.T) {
	st := store.New(t.TempDir())
	reg := device.NewRegistry(st)
	if err := reg.Register(device.New("f1", device.KindFan, "风机1", "z1")); err != nil {
		t.Fatal(err)
	}
	got, err := reg.Get("f1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != device.StatusNormal {
		t.Fatalf("status = %s", got.Status)
	}
	changed, err := reg.SetStatus("f1", device.StatusMaintenance)
	if err != nil {
		t.Fatal(err)
	}
	if changed.Status != device.StatusMaintenance {
		t.Fatalf("status = %s", changed.Status)
	}
	if _, err := reg.SetStatus("f1", device.StatusFault); err == nil {
		t.Fatal("maintenance -> fault must be rejected")
	}
	if _, err := reg.SetFault("f1", "E100"); err != nil {
		t.Fatal(err)
	}
	byZone, err := reg.ListByZone("z1")
	if err != nil {
		t.Fatal(err)
	}
	if len(byZone) != 1 {
		t.Fatalf("zone devices = %d", len(byZone))
	}
	n, err := reg.CountByKind(device.KindFan)
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("fan count = %d", n)
	}
	all, err := reg.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 1 {
		t.Fatalf("device count = %d", len(all))
	}
}
