package audit

import (
	"encoding/json"
	"errors"
	"sort"
	"time"
)

// ErrNoEntry is returned when no matching audit entry exists.
var ErrNoEntry = errors.New("audit: no entry found")

// List returns the audit entries of a zone in chronological order.
func (s *Service) List(zoneID string) ([]Entry, error) {
	lines, err := s.st.ReadLines("audit/records.jsonl")
	if err != nil {
		return nil, err
	}
	var out []Entry
	for _, line := range lines {
		var e Entry
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			continue
		}
		if e.ZoneID == zoneID {
			out = append(out, e)
		}
	}
	return out, nil
}

// Latest returns the newest entry for a zone and source.
func (s *Service) Latest(zoneID, source string) (Entry, bool, error) {
	entries, err := s.List(zoneID)
	if err != nil {
		return Entry{}, false, err
	}
	var found Entry
	ok := false
	for _, e := range entries {
		if e.Source == source && (!ok || e.At.After(found.At)) {
			found = e
			ok = true
		}
	}
	return found, ok, nil
}

// Count returns the number of entries from a source.
func (s *Service) Count(source string) (int, error) {
	lines, err := s.st.ReadLines("audit/records.jsonl")
	if err != nil {
		return 0, err
	}
	n := 0
	for _, line := range lines {
		var e Entry
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			continue
		}
		if e.Source == source {
			n++
		}
	}
	return n, nil
}

// Between returns entries recorded in the half-open interval [from, to).
func (s *Service) Between(from, to time.Time) ([]Entry, error) {
	lines, err := s.st.ReadLines("audit/records.jsonl")
	if err != nil {
		return nil, err
	}
	var out []Entry
	for _, line := range lines {
		var e Entry
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			continue
		}
		if !e.At.Before(from) && e.At.Before(to) {
			out = append(out, e)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].At.Before(out[j].At) })
	return out, nil
}
