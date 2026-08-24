package fire

import (
	"time"

	"github.com/google/uuid"
)

func newID() string {
	return uuid.NewString()
}

// Confirmation is the durable record of a confirmed fire.
type Confirmation struct {
	ID      string    `json:"id"`
	ZoneID  string    `json:"zone_id"`
	AlarmID string    `json:"alarm_id"`
	At      time.Time `json:"at"`
}
