package lane

import "time"

func (c *Controller) buffer(zoneID, state string) error {
	if c.pending[zoneID] == nil {
		c.pending[zoneID] = []PendingCommand{}
	}
	c.pending[zoneID] = append(c.pending[zoneID], PendingCommand{ZoneID: zoneID, State: state, At: time.Now()})
	return nil
}

// FlushPending applies every buffered lane update of a zone.
func (c *Controller) FlushPending(zoneID string) (int, error) {
	cmds := c.pending[zoneID]
	c.pending[zoneID] = nil
	applied := 0
	for _, cmd := range cmds {
		if _, err := c.SetState(cmd.ZoneID, cmd.State); err != nil {
			return applied, err
		}
		applied++
	}
	return applied, nil
}

// PendingCount reports how many updates are buffered for a zone.
func (c *Controller) PendingCount(zoneID string) int {
	return len(c.pending[zoneID])
}
