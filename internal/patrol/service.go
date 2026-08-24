package patrol

import (
	"errors"
	"time"

	"github.com/google/uuid"

	"tunnelops/internal/audit"
	"tunnelops/internal/store"
)

// Service starts, finishes and lists patrol records.
type Service struct {
	st      *store.Store
	records *store.RecordStore
	audit   *audit.Service
}

// NewService wires the patrol service.
func NewService(st *store.Store, a *audit.Service) *Service {
	return &Service{st: st, records: store.NewRecordStore(st), audit: a}
}

// Start opens a patrol round.
func (s *Service) Start(zoneID, inspector string) (Record, error) {
	rec := Record{
		ID:        uuid.NewString(),
		ZoneID:    zoneID,
		Inspector: inspector,
		Status:    StatusOngoing,
		StartedAt: time.Now(),
	}
	if err := s.records.Save("patrol", rec.ID, rec); err != nil {
		return Record{}, err
	}
	_, err := s.audit.Record(audit.SourcePatrol, zoneID, "patrol-start", inspector)
	return rec, err
}

// Finish closes a patrol round with findings.
func (s *Service) Finish(id string, findings []string) (Record, error) {
	rec, err := s.Get(id)
	if err != nil {
		return Record{}, err
	}
	if rec.Status != StatusOngoing {
		return Record{}, errors.New("patrol: record is not ongoing")
	}
	rec.Status = StatusFinished
	rec.Findings = findings
	rec.FinishedAt = time.Now()
	if err := s.records.Save("patrol", rec.ID, rec); err != nil {
		return Record{}, err
	}
	_, err = s.audit.Record(audit.SourcePatrol, rec.ZoneID, "patrol-finish", rec.ID)
	return rec, err
}

// Get returns one patrol record.
func (s *Service) Get(id string) (Record, error) {
	var rec Record
	err := s.records.Load("patrol", id, &rec)
	return rec, err
}

// List returns patrol records of a zone (or all when zoneID is empty).
func (s *Service) List(zoneID string) ([]Record, error) {
	ids, err := s.records.List("patrol")
	if err != nil {
		return nil, err
	}
	var out []Record
	for _, id := range ids {
		rec, err := s.Get(id)
		if err != nil {
			continue
		}
		if zoneID == "" || rec.ZoneID == zoneID {
			out = append(out, rec)
		}
	}
	return out, nil
}

// OngoingCount returns the number of unfinished rounds in a zone.
func (s *Service) OngoingCount(zoneID string) (int, error) {
	records, err := s.List(zoneID)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, rec := range records {
		if rec.Status == StatusOngoing {
			n++
		}
	}
	return n, nil
}
