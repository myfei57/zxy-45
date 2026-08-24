package audit_test

import (
	"testing"
	"time"

	"tunnelops/internal/audit"
	"tunnelops/internal/store"
)

func TestAuditTrail(t *testing.T) {
	st := store.New(t.TempDir())
	svc := audit.NewService(st)
	before := time.Now().Add(-time.Second)
	if _, err := svc.Record(audit.SourceFan, "z1", "start", "f1"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Record(audit.SourceLane, "z1", "set-state", "red"); err != nil {
		t.Fatal(err)
	}
	after := time.Now().Add(time.Second)
	entries, err := svc.List("z1")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 {
		t.Fatalf("entries = %d", len(entries))
	}
	latest, ok, err := svc.Latest("z1", audit.SourceLane)
	if err != nil {
		t.Fatal(err)
	}
	if !ok || latest.Action != "set-state" {
		t.Fatalf("latest = %+v ok=%v", latest, ok)
	}
	n, err := svc.Count(audit.SourceFan)
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("fan entries = %d", n)
	}
	between, err := svc.Between(before, after)
	if err != nil {
		t.Fatal(err)
	}
	if len(between) != 2 {
		t.Fatalf("between = %d", len(between))
	}
}
