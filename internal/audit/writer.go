package audit

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	"tunnelops/internal/store"
)

// Service appends audit entries to the file-backed trail.
type Service struct {
	st *store.Store
}

// NewService creates an audit Service over the shared Store.
func NewService(st *store.Store) *Service {
	return &Service{st: st}
}

// Record appends one entry and returns it.
func (s *Service) Record(source, zoneID, action, detail string) (Entry, error) {
	entry := Entry{
		ID:     uuid.NewString(),
		At:     time.Now(),
		Source: source,
		ZoneID: zoneID,
		Action: action,
		Detail: detail,
	}
	line, err := json.Marshal(entry)
	if err != nil {
		return Entry{}, fmt.Errorf("audit: marshal entry: %w", err)
	}
	if err := s.st.AppendLine("audit/records.jsonl", string(line)); err != nil {
		return Entry{}, err
	}
	return entry, nil
}

// Recordf formats the detail before recording.
func (s *Service) Recordf(source, zoneID, action, format string, args ...any) (Entry, error) {
	return s.Record(source, zoneID, action, fmt.Sprintf(format, args...))
}
