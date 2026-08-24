package patrol_test

import (
	"testing"

	"tunnelops/internal/audit"
	"tunnelops/internal/patrol"
	"tunnelops/internal/store"
)

func TestPatrolLifecycle(t *testing.T) {
	st := store.New(t.TempDir())
	a := audit.NewService(st)
	svc := patrol.NewService(st, a)
	rec, err := svc.Start("z1", "巡检员甲")
	if err != nil {
		t.Fatal(err)
	}
	if rec.Status != patrol.StatusOngoing {
		t.Fatalf("status = %s", rec.Status)
	}
	n, err := svc.OngoingCount("z1")
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("ongoing = %d", n)
	}
	done, err := svc.Finish(rec.ID, []string{"风机方向正常"})
	if err != nil {
		t.Fatal(err)
	}
	if done.Status != patrol.StatusFinished || len(done.Findings) != 1 {
		t.Fatalf("finished = %+v", done)
	}
	records, err := svc.List("z1")
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 {
		t.Fatalf("records = %d", len(records))
	}
	if _, err := svc.Finish(rec.ID, nil); err == nil {
		t.Fatal("finishing twice must fail")
	}
}
