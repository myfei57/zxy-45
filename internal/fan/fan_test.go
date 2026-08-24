package fan_test

import (
	"errors"
	"testing"

	"tunnelops/internal/audit"
	"tunnelops/internal/fan"
	"tunnelops/internal/store"
)

func TestFanStartStop(t *testing.T) {
	st := store.New(t.TempDir())
	a := audit.NewService(st)
	ctrl := fan.NewController(st, a)
	if err := ctrl.Register(fan.NewFan("f1", "风机1", "z1")); err != nil {
		t.Fatal(err)
	}
	if err := ctrl.Start("f1"); err != nil {
		t.Fatal(err)
	}
	state, err := ctrl.StateOf("f1")
	if err != nil {
		t.Fatal(err)
	}
	if state != fan.StateForward {
		t.Fatalf("state = %s", state)
	}
	if err := ctrl.Stop("f1"); err != nil {
		t.Fatal(err)
	}
	state, _ = ctrl.StateOf("f1")
	if state != fan.StateStopped {
		t.Fatalf("state = %s", state)
	}
}

func TestFanFaultBlocksStart(t *testing.T) {
	st := store.New(t.TempDir())
	a := audit.NewService(st)
	ctrl := fan.NewController(st, a)
	if err := ctrl.Register(fan.NewFan("f1", "风机1", "z1")); err != nil {
		t.Fatal(err)
	}
	if err := ctrl.MarkFault("f1"); err != nil {
		t.Fatal(err)
	}
	if err := ctrl.Start("f1"); !errors.Is(err, fan.ErrFanFault) {
		t.Fatalf("expected ErrFanFault, got %v", err)
	}
	if err := ctrl.ClearFault("f1"); err != nil {
		t.Fatal(err)
	}
	if err := ctrl.Start("f1"); err != nil {
		t.Fatal(err)
	}
}

func TestArbitrateWithoutFire(t *testing.T) {
	arb := fan.NewArbitrator()
	if dir := arb.Arbitrate(fan.DirectionForward, fan.DirectionReverse, false); dir != fan.DirectionForward {
		t.Fatalf("ventilation must win without fire, got %s", dir)
	}
}

func TestControllerListing(t *testing.T) {
	st := store.New(t.TempDir())
	a := audit.NewService(st)
	ctrl := fan.NewController(st, a)
	_ = ctrl.Register(fan.NewFan("f1", "风机1", "z1"))
	_ = ctrl.Register(fan.NewFan("f2", "风机2", "z2"))
	z1, err := ctrl.ListByZone("z1")
	if err != nil {
		t.Fatal(err)
	}
	if len(z1) != 1 {
		t.Fatalf("z1 fans = %d", len(z1))
	}
	all, err := ctrl.ListAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 2 {
		t.Fatalf("all fans = %d", len(all))
	}
}
