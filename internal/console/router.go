package console

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"tunnelops/internal/audit"
	"tunnelops/internal/co"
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

// Deps bundles every service the API needs.
type Deps struct {
	Store           *store.Store
	Tunnels         *ns.Registry
	Devices         *device.Registry
	Sensors         *co.SensorRegistry
	Sampler         *co.Sampler
	Calibrator      *co.Calibrator
	Evaluator       *co.Evaluator
	Strategy        *co.Strategy
	Fans            *fan.Controller
	Cascade         *fan.Cascade
	Commands        *fan.CommandService
	Fire            *fire.Service
	Retry           *fire.RetryService
	Lanes           *lane.Controller
	Lights          *light.Controller
	Patrols         *patrol.Service
	PatrolScheduler *patrol.Scheduler
	Quota           *quota.Service
	Audit           *audit.Service
	Health          *health.Collector
}

// API is the HTTP surface of the platform.
type API struct {
	deps Deps
}

// NewAPI creates an API with the given dependencies.
func NewAPI(deps Deps) *API {
	return &API{deps: deps}
}

// Router builds the chi router with middleware and routes.
func (a *API) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(withRequestID, withLogging, withRecovery)
	r.Get("/healthz", a.handleHealthz)
	r.Route("/api", func(r chi.Router) {
		r.Get("/tunnels", a.handleListTunnels)
		r.Post("/tunnels", a.handleCreateTunnel)
		r.Get("/devices", a.handleListDevices)
		r.Post("/devices", a.handleCreateDevice)
		r.Get("/devices/stats", a.handleDeviceStats)
		r.Post("/devices/{id}/status", a.handleSetDeviceStatus)
		r.Post("/devices/{id}/fault", a.handleDeviceFault)
		r.Post("/sensors/{id}/samples", a.handleSample)
		r.Get("/zones/{id}/samples/latest", a.handleLatestSample)
		r.Get("/zones/{id}/samples/history", a.handleSampleHistory)
		r.Post("/zones/{id}/calibrations", a.handleCalibrate)
		r.Post("/zones/{id}/ventilation", a.handleTriggerVentilation)
		r.Post("/zones/{id}/ventilation/direction", a.handleVentilationDirection)
		r.Get("/fans", a.handleListFans)
		r.Post("/fans", a.handleCreateFan)
		r.Get("/fans/{id}", a.handleGetFan)
		r.Post("/fans/{id}/start", a.handleFanStart)
		r.Post("/fans/{id}/stop", a.handleFanStop)
		r.Post("/fans/{id}/direction", a.handleFanDirection)
		r.Post("/fans/{id}/fault", a.handleFanFault)
		r.Post("/fans/{id}/fault-clear", a.handleFanFaultClear)
		r.Get("/fans/directions", a.handleFanDirections)
		r.Post("/fan/commands", a.handleEnqueueCommand)
		r.Get("/fan/commands/pending", a.handlePendingCommands)
		r.Get("/fan/commands/executions", a.handleCommandExecutions)
		r.Get("/lanes/{zone}", a.handleLaneGet)
		r.Post("/lanes/{zone}/update", a.handleLaneUpdate)
		r.Post("/lanes/{zone}/flush", a.handleLaneFlush)
		r.Get("/lights", a.handleListLights)
		r.Post("/lights/apply", a.handleLightApply)
		r.Post("/lights/circuits/{id}/state", a.handleCircuitState)
		r.Post("/fire/detectors", a.handleRegisterDetector)
		r.Post("/fire/alarms", a.handleReportAlarm)
		r.Post("/fire/confirm", a.handleConfirm)
		r.Post("/fire/clear", a.handleClear)
		r.Post("/fire/retry", a.handleRetry)
		r.Get("/fire/linkages", a.handleLinkageZones)
		r.Get("/fire/status/{zone}", a.handleFireStatus)
		r.Get("/patrols", a.handleListPatrols)
		r.Post("/patrols", a.handleStartPatrol)
		r.Post("/patrols/{id}/finish", a.handleFinishPatrol)
		r.Get("/patrols/due", a.handlePatrolsDue)
		r.Post("/patrols/schedules", a.handleAddPatrolSchedule)
		r.Get("/quota/{zone}", a.handleQuota)
		r.Post("/quota/{zone}/reset", a.handleQuotaReset)
		r.Get("/audit", a.handleAudit)
		r.Get("/audit/latest", a.handleAuditLatest)
		r.Get("/health/{zone}", a.handleHealth)
	})
	return r
}
