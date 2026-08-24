package quota

import "tunnelops/internal/store"

// Ledger persists quotas per zone.
type Ledger struct {
	st *store.Store
}

// NewLedger creates a Ledger over the shared Store.
func NewLedger(st *store.Store) *Ledger {
	return &Ledger{st: st}
}

func (l *Ledger) path(zoneID string) string {
	return "quota/" + zoneID + ".json"
}

// Load reads the persisted quota of a zone.
func (l *Ledger) Load(zoneID string) (Quota, error) {
	var q Quota
	err := l.st.ReadJSON(l.path(zoneID), &q)
	return q, err
}

// Save persists a quota.
func (l *Ledger) Save(q Quota) error {
	return l.st.WriteJSON(l.path(q.ZoneID), q)
}
