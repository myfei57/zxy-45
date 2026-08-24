package store

import "time"

// CircuitState is the persisted state of one lighting circuit.
type CircuitState struct {
	CircuitID  string    `json:"circuit_id"`
	GroupID    string    `json:"group_id"`
	ZoneID     string    `json:"zone_id"`
	State      string    `json:"state"`
	Brightness int       `json:"brightness"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// CircuitStore persists lighting circuit states.
type CircuitStore struct {
	st *Store
}

// NewCircuitStore creates a CircuitStore over the shared Store.
func NewCircuitStore(st *Store) *CircuitStore {
	return &CircuitStore{st: st}
}

func (c *CircuitStore) path(circuitID string) string {
	return "light/circuits/" + circuitID + ".json"
}

// SaveState persists a circuit state.
func (c *CircuitStore) SaveState(state CircuitState) error {
	return c.st.WriteJSON(c.path(state.CircuitID), state)
}

// LoadState reads a circuit state.
func (c *CircuitStore) LoadState(circuitID string) (CircuitState, error) {
	var state CircuitState
	err := c.st.ReadJSON(c.path(circuitID), &state)
	return state, err
}

// ListStates returns the circuit states belonging to a zone.
func (c *CircuitStore) ListStates(zoneID string) ([]CircuitState, error) {
	ids, err := c.st.ListFiles("light/circuits")
	if err != nil {
		return nil, err
	}
	var out []CircuitState
	for _, id := range ids {
		state, err := c.LoadState(id)
		if err != nil {
			continue
		}
		if state.ZoneID == zoneID {
			out = append(out, state)
		}
	}
	return out, nil
}
