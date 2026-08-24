package fan

import (
	"errors"

	"tunnelops/internal/audit"
)

// Direction is a fan direction command.
type Direction string

// Fan direction commands.
const (
	DirectionStop    Direction = "stop"
	DirectionForward Direction = "forward"
	DirectionReverse Direction = "reverse"
)

// SetDirection switches a fan only after the direction record is durable, so a
// crash can never leave a fan reversed without evidence.
func (c *Controller) SetDirection(id string, direction Direction) error {
	f, err := c.Get(id)
	if err != nil {
		return err
	}
	if direction != DirectionStop && direction != DirectionForward && direction != DirectionReverse {
		return errors.New("fan: unknown direction " + string(direction))
	}
	from := f.State
	// Persist the direction record first; the fan may only switch once the
	// record is durable. A write failure returns early with the fan still in
	// its original state, so no unrecorded reversal can ever reach the device.
	if _, err := c.RecordDirection(id, from, string(direction)); err != nil {
		return err
	}
	f.State = string(direction)
	f.UpdatedAt = timeNow()
	if err := c.Register(f); err != nil {
		return err
	}
	_, err = c.audit.Record(audit.SourceFan, f.ZoneID, "direction", id+":"+from+"->"+string(direction))
	return err
}
