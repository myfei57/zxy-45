package verifycase

import (
	"testing"
	"time"

	"tunnelops/internal/audit"
	"tunnelops/internal/co"
	"tunnelops/internal/fan"
	"tunnelops/internal/quota"
	"tunnelops/internal/store"
)

// TestTuFanCascadeContinuesAfterFailure verifies one failed fan does not stop
// the remaining cascade.
func TestTuFanCascadeContinuesAfterFailure(t *testing.T) {
	st := store.New(t.TempDir())
	a := audit.NewService(st)
	fans := fan.NewController(st, a)
	if err := fans.Register(fan.NewFan("f1", "1号射流风机", "z1")); err != nil {
		t.Fatal(err)
	}
	if err := fans.Register(fan.NewFan("f2", "2号射流风机", "z1")); err != nil {
		t.Fatal(err)
	}
	if err := fans.MarkFault("f1"); err != nil {
		t.Fatal(err)
	}
	sensors := co.NewSensorRegistry(st)
	if err := sensors.Register(co.Sensor{ID: "s1", ZoneID: "z1", Model: "CO-201"}); err != nil {
		t.Fatal(err)
	}
	q := quota.NewService(st, 100)
	sampler := co.NewSampler(st, sensors, q)
	if _, err := sampler.Sample("z1", "s1", co.RawSample{Raw: 200, At: time.Now()}); err != nil {
		t.Fatal(err)
	}
	params := store.NewParamsStore(st)
	cascade := fan.NewCascade(fans, a)
	strategy := co.NewStrategy(fan.NewArbitrator(), 120, 40)
	evaluator := co.NewEvaluator(params, strategy, cascade, fans, sampler)
	started, err := evaluator.TriggerVentilation("z1")
	if err != nil {
		t.Fatalf("cascade must not stop at the first failure: %v", err)
	}
	if started != 1 {
		t.Fatalf("started = %d, want 1", started)
	}
	state, err := fans.StateOf("f2")
	if err != nil {
		t.Fatal(err)
	}
	if state != fan.StateForward {
		t.Fatalf("f2 must start despite f1 failure, got %s", state)
	}
}
