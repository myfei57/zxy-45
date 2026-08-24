package health

import (
	"tunnelops/internal/device"
	"tunnelops/internal/fan"
)

// FaultCount counts faulty devices.
func FaultCount(devices []device.Device) int {
	n := 0
	for _, d := range devices {
		if d.Status == device.StatusFault {
			n++
		}
	}
	return n
}

// RunningFanCount counts fans that are not stopped.
func RunningFanCount(fans []fan.Fan) int {
	n := 0
	for _, f := range fans {
		if f.State != fan.StateStopped {
			n++
		}
	}
	return n
}

// Healthy reports whether a zone has no faults, no active fire and quota left.
func (r Report) Healthy() bool {
	return r.FaultCount == 0 && !r.FireLinkageActive && r.QuotaRemaining > 0
}
