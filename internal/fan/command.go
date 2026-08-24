package fan

import (
	"errors"
	"time"

	"github.com/google/uuid"

	"tunnelops/internal/audit"
	"tunnelops/internal/store"
)

// CommandService manages fan control commands and their execution records.
type CommandService struct {
	commands *store.CommandStore
	ctrl     *Controller
	audit    *audit.Service
}

// NewCommandService creates a CommandService.
func NewCommandService(st *store.Store, ctrl *Controller, a *audit.Service) *CommandService {
	return &CommandService{commands: store.NewCommandStore(st), ctrl: ctrl, audit: a}
}

// Enqueue creates a pending command.
func (cs *CommandService) Enqueue(zoneID, targetID, action string) (store.CommandRecord, error) {
	rec := store.CommandRecord{
		ID:       uuid.NewString(),
		ZoneID:   zoneID,
		TargetID: targetID,
		Action:   action,
		Status:   "pending",
		At:       time.Now(),
	}
	if err := cs.commands.Save(rec); err != nil {
		return store.CommandRecord{}, err
	}
	return rec, nil
}

// Execute sends a command to the fan controller and records the execution.
func (cs *CommandService) Execute(id string) error {
	rec, err := cs.commands.Load(id)
	if err != nil {
		return err
	}
	switch rec.Action {
	case "start":
		err = cs.ctrl.Start(rec.TargetID)
	case "stop":
		err = cs.ctrl.Stop(rec.TargetID)
	case "reverse":
		err = cs.ctrl.SetDirection(rec.TargetID, DirectionReverse)
	default:
		return errors.New("fan: unknown command action " + rec.Action)
	}
	if err != nil {
		return err
	}
	rec.Status = "executed"
	rec.Attempts++
	if err := cs.commands.Save(rec); err != nil {
		return err
	}
	_, err = cs.audit.Record(audit.SourceFan, rec.ZoneID, "command-executed", rec.ID)
	return err
}

// Pending returns the unexecuted commands of a zone.
func (cs *CommandService) Pending(zoneID string) ([]store.CommandRecord, error) {
	records, err := cs.commands.ListByZone(zoneID)
	if err != nil {
		return nil, err
	}
	var out []store.CommandRecord
	for _, rec := range records {
		if rec.Status != "executed" {
			out = append(out, rec)
		}
	}
	return out, nil
}

// AllForZone returns every command of a zone, executed or not.
func (cs *CommandService) AllForZone(zoneID string) ([]store.CommandRecord, error) {
	return cs.commands.ListByZone(zoneID)
}

// IsExecuted reports whether a command already has a recorded execution.
func (cs *CommandService) IsExecuted(id string) (bool, error) {
	rec, err := cs.commands.Load(id)
	if err != nil {
		return false, err
	}
	return rec.Status == "executed", nil
}

// ExecutionCount returns how many executions of an action were recorded.
func (cs *CommandService) ExecutionCount(zoneID, action string) (int, error) {
	return cs.commands.Count(zoneID, action)
}
