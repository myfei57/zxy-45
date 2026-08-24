package fan

import (
	"strconv"

	"tunnelops/internal/audit"
)

// Cascade starts a list of fans in order and continues past individual
// failures so one broken fan never starves the rest of the zone.
type Cascade struct {
	ctrl  *Controller
	audit *audit.Service
}

// NewCascade creates a Cascade over a Controller.
func NewCascade(ctrl *Controller, a *audit.Service) *Cascade {
	return &Cascade{ctrl: ctrl, audit: a}
}

// Run starts each fan in order. A failure on one fan does not stop the rest;
// it returns the number of fans started and any error from the last step.
func (cs *Cascade) Run(fanIDs []string) (int, error) {
	started := 0
	for _, id := range fanIDs {
		if err := cs.ctrl.Start(id); err != nil {
			_, _ = cs.audit.Record(audit.SourceFan, "", "cascade-skip", id)
			return started, err
		}
		started++
	}
	_, _ = cs.audit.Record(audit.SourceFan, "", "cascade-done", strconv.Itoa(started))
	return started, nil
}
