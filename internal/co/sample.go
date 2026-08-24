package co

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"tunnelops/internal/quota"
	"tunnelops/internal/store"
)

// RawSample is the raw detector reading before calibration.
type RawSample struct {
	Raw float64   `json:"raw"`
	At  time.Time `json:"at"`
}

// SampleRecord is one persisted, quota-approved sample.
type SampleRecord struct {
	ID       string    `json:"id"`
	ZoneID   string    `json:"zone_id"`
	SensorID string    `json:"sensor_id"`
	Raw      float64   `json:"raw"`
	At       time.Time `json:"at"`
}

// Sampler ingests raw CO samples under the zone quota.
type Sampler struct {
	st      *store.Store
	sensors *SensorRegistry
	quota   *quota.Service
}

// NewSampler wires the sampler.
func NewSampler(st *store.Store, sensors *SensorRegistry, q *quota.Service) *Sampler {
	return &Sampler{st: st, sensors: sensors, quota: q}
}

func (s *Sampler) path(zoneID string) string {
	return "co/samples/" + zoneID + ".jsonl"
}

// Sample consumes one quota slot and persists the reading.
func (s *Sampler) Sample(zoneID, sensorID string, raw RawSample) (SampleRecord, error) {
	if _, err := s.sensors.Get(sensorID); err != nil {
		return SampleRecord{}, err
	}
	if err := s.quota.Consume(zoneID); err != nil {
		return SampleRecord{}, err
	}
	rec := SampleRecord{
		ID:       uuid.NewString(),
		ZoneID:   zoneID,
		SensorID: sensorID,
		Raw:      raw.Raw,
		At:       raw.At,
	}
	line, err := json.Marshal(rec)
	if err != nil {
		return SampleRecord{}, err
	}
	if err := s.st.AppendLine(s.path(zoneID), string(line)); err != nil {
		_ = s.quota.Refund(zoneID)
		return SampleRecord{}, err
	}
	return rec, nil
}

// Latest returns the most recent sample of a zone.
func (s *Sampler) Latest(zoneID string) (SampleRecord, error) {
	lines, err := s.st.ReadLines(s.path(zoneID))
	if err != nil {
		return SampleRecord{}, err
	}
	if len(lines) == 0 {
		return SampleRecord{}, store.ErrNotFound
	}
	var rec SampleRecord
	if err := json.Unmarshal([]byte(lines[len(lines)-1]), &rec); err != nil {
		return SampleRecord{}, err
	}
	return rec, nil
}

// History returns the most recent samples of a zone.
func (s *Sampler) History(zoneID string, limit int) ([]SampleRecord, error) {
	lines, err := s.st.ReadLines(s.path(zoneID))
	if err != nil {
		return nil, err
	}
	start := 0
	if limit > 0 && len(lines) > limit {
		start = len(lines) - limit
	}
	var out []SampleRecord
	for _, line := range lines[start:] {
		var rec SampleRecord
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			continue
		}
		out = append(out, rec)
	}
	return out, nil
}
