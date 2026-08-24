package store

// PlanStore persists fire linkage plans per zone.
type PlanStore struct {
	st *Store
}

// NewPlanStore creates a PlanStore over the shared Store.
func NewPlanStore(st *Store) *PlanStore {
	return &PlanStore{st: st}
}

func (p *PlanStore) path(zoneID string) string {
	return "fire/plans/" + zoneID + ".json"
}

// Save persists a linkage plan. v is any JSON-serialisable plan value.
func (p *PlanStore) Save(zoneID string, v any) error {
	return p.st.WriteJSON(p.path(zoneID), v)
}

// Load reads a linkage plan into v.
func (p *PlanStore) Load(zoneID string, v any) error {
	return p.st.ReadJSON(p.path(zoneID), v)
}

// Exists reports whether a plan was persisted for the zone.
func (p *PlanStore) Exists(zoneID string) bool {
	return p.st.Exists(p.path(zoneID))
}
