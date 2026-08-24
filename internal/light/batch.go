package light

import (
	"time"
)

// applyGroup drives every circuit of a group to the slot brightness.
func (c *Controller) applyGroup(g Group, slot Slot) error {
	for _, circuitID := range g.CircuitIDs {
		state, err := c.circuits.LoadState(circuitID)
		if err != nil {
			continue
		}
		state.State = CircuitOn
		state.Brightness = slot.Brightness
		state.UpdatedAt = time.Now()
		if err := c.circuits.SaveState(state); err != nil {
			return err
		}
	}
	return nil
}
