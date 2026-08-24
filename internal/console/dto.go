// Package console exposes the TunnelOps HTTP API.
package console

import "time"

type healthResponse struct {
	Status string `json:"status"`
}

type deviceRequest struct {
	ID     string `json:"id"`
	Kind   string `json:"kind"`
	Name   string `json:"name"`
	ZoneID string `json:"zone_id"`
}

type statusRequest struct {
	Status string `json:"status"`
}

type faultRequest struct {
	Code string `json:"code"`
}

type sampleRequest struct {
	SensorID string  `json:"sensor_id"`
	Raw      float64 `json:"raw"`
	At       string  `json:"at,omitempty"`
}

type calibrationRequest struct {
	Slope  float64 `json:"slope"`
	Offset float64 `json:"offset"`
}

type ventilationDirectionRequest struct {
	FireActive    bool   `json:"fire_active"`
	FireDirection string `json:"fire_direction"`
}

type fanRequest struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	ZoneID string `json:"zone_id"`
}

type directionRequest struct {
	Direction string `json:"direction"`
}

type commandRequest struct {
	ZoneID   string `json:"zone_id"`
	TargetID string `json:"target_id"`
	Action   string `json:"action"`
}

type detectorRequest struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Meter int    `json:"meter"`
}

type alarmRequest struct {
	DetectorID string `json:"detector_id"`
}

type zoneRequest struct {
	ZoneID string `json:"zone_id"`
}

type laneUpdateRequest struct {
	State string `json:"state"`
}

type circuitRequest struct {
	State string `json:"state"`
}

type patrolRequest struct {
	ZoneID    string   `json:"zone_id"`
	Inspector string   `json:"inspector"`
	Findings  []string `json:"findings,omitempty"`
}

type patrolScheduleRequest struct {
	ID        string `json:"id"`
	ZoneID    string `json:"zone_id"`
	Hour      int    `json:"hour"`
	Inspector string `json:"inspector"`
}

type tunnelCreateRequest struct {
	ID    string    `json:"id"`
	Name  string    `json:"name"`
	Zones []zoneDef `json:"zones"`
}

type zoneDef struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	StartMeter int    `json:"start_meter"`
	EndMeter   int    `json:"end_meter"`
}

type fireStatusResponse struct {
	ZoneID        string      `json:"zone_id"`
	Alarm         interface{} `json:"alarm,omitempty"`
	HasAlarm      bool        `json:"has_alarm"`
	Confirmation  interface{} `json:"confirmation,omitempty"`
	HasConfirmed  bool        `json:"has_confirmed"`
	PlanPersisted bool        `json:"plan_persisted"`
}

type laneStatusResponse struct {
	Indicator     interface{} `json:"indicator,omitempty"`
	PendingCount  int         `json:"pending_count"`
}

type quotaResponse struct {
	ZoneID    string `json:"zone_id"`
	Remaining int    `json:"remaining"`
	Available bool   `json:"available"`
}

type auditEntryView struct {
	ID     string    `json:"id"`
	At     time.Time `json:"at"`
	Source string    `json:"source"`
	ZoneID string    `json:"zone_id"`
	Action string    `json:"action"`
	Detail string    `json:"detail"`
}
