package light

import (
	"time"

	"tunnelops/internal/audit"
)

// SetCircuit switches one circuit without affecting the rest of its group.
func (c *Controller) SetCircuit(circuitID, state string) error {
	cur, err := c.circuits.LoadState(circuitID)
	if err != nil {
		return err
	}
	cur.State = state
	cur.UpdatedAt = timeNow()
	if err := c.circuits.SaveState(cur); err != nil {
		return err
	}
	_, err = c.audit.Record(audit.SourceLight, cur.ZoneID, "circuit", circuitID+":"+state)
	return err
}

func timeNow() time.Time {
	return time.Now()
}
