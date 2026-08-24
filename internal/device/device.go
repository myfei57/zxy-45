// Package device models electromechanical equipment registration and status.
package device

import "time"

// Kinds of equipment managed by the platform.
const (
	KindFan           = "fan"
	KindCoSensor      = "co_sensor"
	KindFireDetector  = "fire_detector"
	KindLaneIndicator = "lane_indicator"
	KindLightGroup    = "light_group"
	KindPump          = "pump"
)

// Device is one registered piece of tunnel equipment.
type Device struct {
	ID          string    `json:"id"`
	Kind        string    `json:"kind"`
	Name        string    `json:"name"`
	ZoneID      string    `json:"zone_id"`
	Status      string    `json:"status"`
	FaultCode   string    `json:"fault_code,omitempty"`
	InstalledAt time.Time `json:"installed_at"`
}

// New creates a device in the normal status.
func New(id, kind, name, zoneID string) Device {
	return Device{
		ID: id, Kind: kind, Name: name, ZoneID: zoneID,
		Status: StatusNormal, InstalledAt: time.Now(),
	}
}
