package fire

import (
	"tunnelops/internal/audit"
	"tunnelops/internal/fan"
)

// RetryService re-sends fan control commands after a fire. Commands whose
// execution is already recorded must never be sent again.
type RetryService struct {
	commands *fan.CommandService
	audit    *audit.Service
}

// NewRetryService wires the retry service.
func NewRetryService(commands *fan.CommandService, a *audit.Service) *RetryService {
	return &RetryService{commands: commands, audit: a}
}

// Retry sends every zone command that has no recorded execution.
func (r *RetryService) Retry(zoneID string) (int, error) {
	all, err := r.commands.AllForZone(zoneID)
	if err != nil {
		return 0, err
	}
	sent := 0
	for _, rec := range all {
		executed, err := r.commands.IsExecuted(rec.ID)
		if err != nil {
			continue
		}
		if executed {
			continue
		}
		if err := r.commands.Execute(rec.ID); err != nil {
			continue
		}
		sent++
	}
	_, _ = r.audit.Recordf(audit.SourceFire, zoneID, "retry", "sent=%d", sent)
	return sent, nil
}
