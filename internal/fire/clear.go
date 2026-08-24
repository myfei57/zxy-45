package fire

import (
	"time"

	"tunnelops/internal/audit"
	"tunnelops/internal/fan"
)

// Clear ends a fire for a zone: buffered lane commands are discarded and the
// exhaust fans return to stop.
func (s *Service) Clear(zoneID string) error {
	if _, err := s.lanes.FlushPending(zoneID); err != nil {
		return err
	}
	delete(s.activeAlarms, zoneID)
	s.linkages[zoneID] = false
	fansInZone, err := s.fans.ListByZone(zoneID)
	if err != nil {
		return err
	}
	for _, f := range fansInZone {
		if err := s.fans.SetDirection(f.ID, fan.DirectionStop); err != nil {
			return err
		}
	}
	_, err = s.audit.Record(audit.SourceFire, zoneID, "clear", time.Now().Format(time.RFC3339))
	return err
}
