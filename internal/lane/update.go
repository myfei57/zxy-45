package lane

import "tunnelops/internal/audit"

// Update changes a lane indicator. While a fire is active in the zone the
// update is buffered instead of being applied immediately.
func (c *Controller) Update(zoneID, state string) (Indicator, error) {
	if c.fireMode[zoneID] {
		if err := c.buffer(zoneID, state); err != nil {
			return Indicator{}, err
		}
		return c.Get(zoneID)
	}
	return c.SetState(zoneID, state)
}

// EnterFireMode starts buffering lane updates for a zone.
func (c *Controller) EnterFireMode(zoneID string) error {
	c.fireMode[zoneID] = true
	if c.pending[zoneID] == nil {
		c.pending[zoneID] = []PendingCommand{}
	}
	_, err := c.audit.Record(audit.SourceLane, zoneID, "fire-mode", "on")
	return err
}

// ExitFireMode stops fire mode and discards buffered updates so stale fire
// period commands can never replay after the fire is over.
func (c *Controller) ExitFireMode(zoneID string) error {
	c.fireMode[zoneID] = false
	c.pending[zoneID] = nil
	_, err := c.audit.Record(audit.SourceLane, zoneID, "fire-mode", "off")
	return err
}
