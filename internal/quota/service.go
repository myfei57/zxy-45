package quota

import (
	"fmt"
	"time"

	"tunnelops/internal/store"
)

// Service applies the daily sampling limit on top of the ledger.
type Service struct {
	ledger     *Ledger
	dailyLimit int
}

// NewService creates a quota Service with a daily limit.
func NewService(st *store.Store, dailyLimit int) *Service {
	return &Service{ledger: NewLedger(st), dailyLimit: dailyLimit}
}

func today() string {
	return time.Now().Format("2006-01-02")
}

// Check reports whether a zone still has quota today.
func (s *Service) Check(zoneID string) (bool, error) {
	q, err := s.current(zoneID)
	if err != nil {
		return false, err
	}
	return q.Used < q.DailyLimit, nil
}

// Consume reserves one sample slot for a zone.
func (s *Service) Consume(zoneID string) error {
	q, err := s.current(zoneID)
	if err != nil {
		return err
	}
	if q.Used >= q.DailyLimit {
		return fmt.Errorf("quota: zone %s exceeded daily limit %d", zoneID, q.DailyLimit)
	}
	q.Used++
	return s.ledger.Save(q)
}

// Refund releases one unused sample slot.
func (s *Service) Refund(zoneID string) error {
	q, err := s.current(zoneID)
	if err != nil {
		return err
	}
	if q.Used > 0 {
		q.Used--
	}
	return s.ledger.Save(q)
}

// Remaining returns how many samples may still be taken today.
func (s *Service) Remaining(zoneID string) (int, error) {
	q, err := s.current(zoneID)
	if err != nil {
		return 0, err
	}
	remaining := q.DailyLimit - q.Used
	if remaining < 0 {
		remaining = 0
	}
	return remaining, nil
}

// ResetDay zeroes usage for every zone on the given date.
func (s *Service) ResetDay(date string) error {
	ids, err := s.ledger.st.ListFiles("quota")
	if err != nil {
		return err
	}
	for _, id := range ids {
		q, err := s.ledger.Load(id)
		if err != nil {
			continue
		}
		q.Date = date
		q.Used = 0
		if err := s.ledger.Save(q); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) current(zoneID string) (Quota, error) {
	q, err := s.ledger.Load(zoneID)
	if err == store.ErrNotFound {
		return New(zoneID, today(), s.dailyLimit), nil
	}
	if err != nil {
		return Quota{}, err
	}
	if q.Date != today() {
		q.Date = today()
		q.Used = 0
	}
	return q, nil
}
