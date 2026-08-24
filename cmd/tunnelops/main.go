package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"tunnelops/internal/audit"
	"tunnelops/internal/co"
	"tunnelops/internal/console"
	"tunnelops/internal/device"
	"tunnelops/internal/fan"
	"tunnelops/internal/fire"
	"tunnelops/internal/health"
	"tunnelops/internal/lane"
	"tunnelops/internal/light"
	"tunnelops/internal/ns"
	"tunnelops/internal/patrol"
	"tunnelops/internal/quota"
	"tunnelops/internal/store"
)

func main() {
	cfg := loadConfig()
	if err := run(cfg); err != nil {
		log.Fatalf("tunnelops: %v", err)
	}
}

func run(cfg config) error {
	st := store.New(cfg.Data)
	auditSvc := audit.NewService(st)

	tunnels := ns.NewRegistry(st)
	devices := device.NewRegistry(st)
	sensors := co.NewSensorRegistry(st)
	quotaSvc := quota.NewService(st, 2000)
	params := store.NewParamsStore(st)

	fans := fan.NewController(st, auditSvc)
	lanes := lane.NewController(st, auditSvc)
	arbitrator := fan.NewArbitrator()
	strategy := co.NewStrategy(arbitrator, 120, 40)
	cascade := fan.NewCascade(fans, auditSvc)
	sampler := co.NewSampler(st, sensors, quotaSvc)
	evaluator := co.NewEvaluator(params, strategy, cascade, fans, sampler)
	calibrator := co.NewCalibrator(params)
	commands := fan.NewCommandService(st, fans, auditSvc)
	retry := fire.NewRetryService(commands, auditSvc)
	patrols := patrol.NewService(st, auditSvc)
	scheduler := patrol.NewScheduler(st)

	tunnel := ns.NewTunnel("t1", "南山隧道")
	if err := tunnel.AddZone("z1", "进口段", 0, 100); err != nil {
		return err
	}
	if err := tunnel.AddZone("z2", "中段", 100, 200); err != nil {
		return err
	}
	if err := tunnel.AddZone("z3", "出口段", 200, 300); err != nil {
		return err
	}
	if err := tunnels.SaveTunnel(*tunnel); err != nil {
		return err
	}
	zoneMap := ns.NewZoneMap(tunnel)
	resolver := fire.NewZoneResolver(zoneMap)
	detectors := fire.NewDetectorRegistry(st)
	fireSvc := fire.NewService(st, resolver, fans, lanes, auditSvc, detectors)

	// Seed demo equipment so the console has live data on first start.
	_ = devices.Register(device.New("dev-f1", device.KindFan, "1号射流风机", "z1"))
	_ = fans.Register(fan.NewFan("f1", "1号射流风机", "z1"))
	_ = fans.Register(fan.NewFan("f2", "2号射流风机", "z1"))
	_ = sensors.Register(co.Sensor{ID: "s1", ZoneID: "z1", Model: "CO-201", InstalledAt: time.Now()})
	if _, err := fireSvc.RegisterDetector(fire.Detector{ID: "d1", Name: "1号探测器", Meter: 50}); err != nil {
		log.Printf("seed detector: %v", err)
	}
	_ = lanes.Register(lane.Indicator{ID: "ind-z1", ZoneID: "z1", State: lane.StateGreen})
	_ = lanes.Register(lane.Indicator{ID: "ind-z2", ZoneID: "z2", State: lane.StateGreen})
	_ = lanes.Register(lane.Indicator{ID: "ind-z3", ZoneID: "z3", State: lane.StateGreen})

	schedule := light.NewSchedule("s1", "", []light.Slot{
		{StartHour: 0, EndHour: 8, Brightness: 40},
		{StartHour: 8, EndHour: 16, Brightness: 85},
		{StartHour: 16, EndHour: 24, Brightness: 60},
	})
	lights := light.NewController(st, schedule, co.SystemClock{}, auditSvc)
	_ = lights.RegisterCircuit(light.Circuit{ID: "c1", GroupID: "g1", ZoneID: "z1", Name: "C1"})
	_ = lights.RegisterCircuit(light.Circuit{ID: "c2", GroupID: "g1", ZoneID: "z1", Name: "C2"})
	_ = lights.RegisterGroup(light.Group{ID: "g1", ZoneID: "z1", Name: "G1", CircuitIDs: []string{"c1", "c2"}})
	_ = devices.Register(device.New("dev-g1", device.KindLightGroup, "G1 照明组", "z1"))

	collector := health.NewCollector(devices, fans, fireSvc, quotaSvc, auditSvc)

	api := console.NewAPI(console.Deps{
		Store:           st,
		Tunnels:         tunnels,
		Devices:         devices,
		Sensors:         sensors,
		Sampler:         sampler,
		Calibrator:      calibrator,
		Evaluator:       evaluator,
		Strategy:        strategy,
		Fans:            fans,
		Cascade:         cascade,
		Commands:        commands,
		Fire:            fireSvc,
		Retry:           retry,
		Lanes:           lanes,
		Lights:          lights,
		Patrols:         patrols,
		PatrolScheduler: scheduler,
		Quota:           quotaSvc,
		Audit:           auditSvc,
		Health:          collector,
	})

	srv := console.NewServer(api, cfg.Addr)
	done := make(chan struct{})
	go func() {
		if err := srv.Start(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("server stopped: %v", err)
		}
		close(done)
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		return err
	}
	<-done
	return nil
}
