package verifycase

import (
	"testing"

	"tunnelops/internal/audit"
	"tunnelops/internal/fan"
	"tunnelops/internal/fire"
	"tunnelops/internal/store"
)

// TestTuFanRetrySkipsExecuted verifies retry never re-sends a command whose
// execution is already recorded.
func TestTuFanRetrySkipsExecuted(t *testing.T) {
	st := store.New(t.TempDir())
	a := audit.NewService(st)
	fans := fan.NewController(st, a)
	if err := fans.Register(fan.NewFan("f1", "1号射流风机", "z1")); err != nil {
		t.Fatal(err)
	}
	commands := fan.NewCommandService(st, fans, a)
	retry := fire.NewRetryService(commands, a)
	cmd, err := commands.Enqueue("z1", "f1", "start")
	if err != nil {
		t.Fatal(err)
	}
	if err := commands.Execute(cmd.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := retry.Retry("z1"); err != nil {
		t.Fatal(err)
	}
	count, err := commands.ExecutionCount("z1", "start")
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("retry must not re-send an executed start, count=%d", count)
	}
}
