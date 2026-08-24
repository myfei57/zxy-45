package quota_test

import (
	"testing"
	"time"

	"tunnelops/internal/quota"
	"tunnelops/internal/store"
)

func TestQuotaConsumeAndReset(t *testing.T) {
	st := store.New(t.TempDir())
	svc := quota.NewService(st, 3)
	if err := svc.Consume("z1"); err != nil {
		t.Fatal(err)
	}
	if err := svc.Consume("z1"); err != nil {
		t.Fatal(err)
	}
	remaining, err := svc.Remaining("z1")
	if err != nil {
		t.Fatal(err)
	}
	if remaining != 1 {
		t.Fatalf("remaining = %d", remaining)
	}
	if err := svc.Consume("z1"); err != nil {
		t.Fatal(err)
	}
	if err := svc.Consume("z1"); err == nil {
		t.Fatal("fourth consume must fail")
	}
	ok, err := svc.Check("z1")
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Fatal("exhausted quota must not be available")
	}
	if err := svc.ResetDay(time.Now().Format("2006-01-02")); err != nil {
		t.Fatal(err)
	}
	remaining, _ = svc.Remaining("z1")
	if remaining != 3 {
		t.Fatalf("remaining after reset = %d", remaining)
	}
}
