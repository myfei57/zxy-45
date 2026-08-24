package co_test

import (
	"testing"
	"time"

	"tunnelops/internal/co"
	"tunnelops/internal/quota"
	"tunnelops/internal/store"
)

func TestSampleAndEvaluateDefault(t *testing.T) {
	st := store.New(t.TempDir())
	q := quota.NewService(st, 100)
	sensors := co.NewSensorRegistry(st)
	if err := sensors.Register(co.Sensor{ID: "s1", ZoneID: "z1", Model: "CO-201"}); err != nil {
		t.Fatal(err)
	}
	sampler := co.NewSampler(st, sensors, q)
	rec, err := sampler.Sample("z1", "s1", co.RawSample{Raw: 42, At: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	if rec.ZoneID != "z1" || rec.Raw != 42 {
		t.Fatalf("record = %+v", rec)
	}
	latest, err := sampler.Latest("z1")
	if err != nil {
		t.Fatal(err)
	}
	if latest.ID != rec.ID {
		t.Fatalf("latest id = %s", latest.ID)
	}
	history, err := sampler.History("z1", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(history) != 1 {
		t.Fatalf("history = %d", len(history))
	}
	params := store.NewParamsStore(st)
	eval := co.NewEvaluator(params, nil, nil, nil, sampler)
	reading, err := eval.Evaluate("z1", co.RawSample{Raw: 42, At: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	if reading != 42 {
		t.Fatalf("default calibration must pass raw through, got %v", reading)
	}
}

func TestStrategyPlanFans(t *testing.T) {
	strategy := co.NewStrategy(nil, 120, 40)
	if got := strategy.PlanFans(200, []string{"a", "b", "c"}); len(got) != 3 {
		t.Fatalf("high concentration must start every fan, got %v", got)
	}
	if got := strategy.PlanFans(50, []string{"a", "b", "c"}); len(got) != 1 {
		t.Fatalf("low concentration must start one fan, got %v", got)
	}
}
