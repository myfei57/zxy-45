package fire

import "tunnelops/internal/ns"

// ZoneResolver attributes detectors and metre positions to tunnel zones.
type ZoneResolver struct {
	zoneMap *ns.ZoneMap
}

// NewZoneResolver creates a ZoneResolver over a namespace ZoneMap.
func NewZoneResolver(zoneMap *ns.ZoneMap) *ZoneResolver {
	return &ZoneResolver{zoneMap: zoneMap}
}

// Resolve returns the zone id owning a detector.
func (r *ZoneResolver) Resolve(detectorID string) (string, error) {
	return r.zoneMap.ZoneForDetector(detectorID)
}

// ResolveMeter returns the zone containing a metre position.
func (r *ZoneResolver) ResolveMeter(meter int) (ns.Zone, error) {
	return r.zoneMap.ZoneAtMeter(meter)
}

// Attach binds a detector to the namespace map.
func (r *ZoneResolver) Attach(detectorID string, meter int) error {
	return r.zoneMap.Attach(detectorID, meter)
}
