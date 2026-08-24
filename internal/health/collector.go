package health

import (
	"tunnelops/internal/audit"
	"tunnelops/internal/device"
	"tunnelops/internal/fan"
	"tunnelops/internal/fire"
	"tunnelops/internal/quota"
)

// Collector gathers the zone health snapshot from every subsystem.
type Collector struct {
	devices *device.Registry
	fans    *fan.Controller
	fire    *fire.Service
	quota   *quota.Service
	audit   *audit.Service
}

// NewCollector wires the health collector.
func NewCollector(devices *device.Registry, fans *fan.Controller, fireSvc *fire.Service, q *quota.Service, a *audit.Service) *Collector {
	return &Collector{devices: devices, fans: fans, fire: fireSvc, quota: q, audit: a}
}

// Collect builds a health report for a zone.
func (c *Collector) Collect(zoneID string) (Report, error) {
	report := NewReport(zoneID)
	devices, err := c.devices.ListByZone(zoneID)
	if err != nil {
		return Report{}, err
	}
	report.DeviceCount = len(devices)
	report.FaultCount = FaultCount(devices)
	fans, err := c.fans.ListByZone(zoneID)
	if err != nil {
		return Report{}, err
	}
	report.FanCount = len(fans)
	report.RunningFanCount = RunningFanCount(fans)
	_, report.FireLinkageActive, err = c.fire.ActiveAlarm(zoneID)
	if err != nil {
		return Report{}, err
	}
	report.QuotaRemaining, err = c.quota.Remaining(zoneID)
	if err != nil {
		return Report{}, err
	}
	entries, err := c.audit.List(zoneID)
	if err != nil {
		return Report{}, err
	}
	report.AuditEntries = len(entries)
	return report, nil
}
