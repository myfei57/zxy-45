package ns

import (
	"errors"
	"fmt"
)

// DetectorRef binds a fire detector to a metre position and its zone.
type DetectorRef struct {
	DetectorID string `json:"detector_id"`
	Meter      int    `json:"meter"`
	ZoneID     string `json:"zone_id"`
}

// ZoneMap resolves detectors and metre positions to tunnel zones.
type ZoneMap struct {
	tunnel    *Tunnel
	detectors map[string]DetectorRef
}

// NewZoneMap creates a ZoneMap for a tunnel.
func NewZoneMap(tunnel *Tunnel) *ZoneMap {
	return &ZoneMap{tunnel: tunnel, detectors: make(map[string]DetectorRef)}
}

// Attach binds a detector to a metre position and resolves its zone.
func (m *ZoneMap) Attach(detectorID string, meter int) error {
	zone, err := m.ZoneAtMeter(meter)
	if err != nil {
		return err
	}
	m.detectors[detectorID] = DetectorRef{DetectorID: detectorID, Meter: meter, ZoneID: zone.ID}
	return nil
}

// ZoneForDetector returns the zone id owning a detector.
func (m *ZoneMap) ZoneForDetector(detectorID string) (string, error) {
	ref, ok := m.detectors[detectorID]
	if !ok {
		return "", fmt.Errorf("ns: detector %s is not attached", detectorID)
	}
	return ref.ZoneID, nil
}

// ZoneAtMeter returns the zone containing a metre position. A detector exactly
// on a zone boundary belongs to the later zone.
func (m *ZoneMap) ZoneAtMeter(meter int) (Zone, error) {
	for _, z := range m.tunnel.Zones {
		if z.Contains(meter) || z.EndMeter == meter {
			return z, nil
		}
	}
	return Zone{}, errors.New("ns: no zone contains metre position")
}
