package store

// RecordStore persists JSON records grouped by category and id.
type RecordStore struct {
	st *Store
}

// NewRecordStore creates a RecordStore over the shared Store.
func NewRecordStore(st *Store) *RecordStore {
	return &RecordStore{st: st}
}

func (r *RecordStore) path(category, id string) string {
	return "records/" + category + "/" + id + ".json"
}

// Save persists one record.
func (r *RecordStore) Save(category, id string, v any) error {
	return r.st.WriteJSON(r.path(category, id), v)
}

// Load reads one record into v.
func (r *RecordStore) Load(category, id string, v any) error {
	return r.st.ReadJSON(r.path(category, id), v)
}

// Exists reports whether a record exists.
func (r *RecordStore) Exists(category, id string) bool {
	return r.st.Exists(r.path(category, id))
}

// List returns the record ids stored under a category.
func (r *RecordStore) List(category string) ([]string, error) {
	return r.st.ListFiles("records/" + category)
}
