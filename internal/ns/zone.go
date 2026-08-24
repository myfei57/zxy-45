// Package ns provides tunnel and zone namespaces plus detector zone mapping.
package ns

import (
	"errors"
	"fmt"
)

// Zone is a contiguous tunnel section expressed in metres. Zones are half-open
// intervals [StartMeter, EndMeter): a detector on a boundary belongs to the
// later zone.
type Zone struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	StartMeter int    `json:"start_meter"`
	EndMeter   int    `json:"end_meter"`
}

// Contains reports whether a metre position lies inside the zone.
func (z Zone) Contains(meter int) bool {
	return meter >= z.StartMeter && meter < z.EndMeter
}

// Tunnel is the top-level namespace for one road tunnel.
type Tunnel struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Zones []Zone `json:"zones"`
}

// NewTunnel creates an empty tunnel.
func NewTunnel(id, name string) *Tunnel {
	return &Tunnel{ID: id, Name: name}
}

// AddZone appends a zone after validating the metre range and overlap.
func (t *Tunnel) AddZone(id, name string, startMeter, endMeter int) error {
	if startMeter < 0 || endMeter <= startMeter {
		return errors.New("ns: invalid zone metre range")
	}
	if _, exists := t.ZoneByID(id); exists {
		return fmt.Errorf("ns: duplicate zone id %s", id)
	}
	for _, z := range t.Zones {
		if startMeter < z.EndMeter && endMeter > z.StartMeter {
			return fmt.Errorf("ns: zone %s overlaps zone %s", id, z.ID)
		}
	}
	t.Zones = append(t.Zones, Zone{ID: id, Name: name, StartMeter: startMeter, EndMeter: endMeter})
	return nil
}

// ZoneByID returns a zone by its id.
func (t *Tunnel) ZoneByID(id string) (Zone, bool) {
	for _, z := range t.Zones {
		if z.ID == id {
			return z, true
		}
	}
	return Zone{}, false
}

// ZoneCount returns the number of configured zones.
func (t *Tunnel) ZoneCount() int {
	return len(t.Zones)
}
