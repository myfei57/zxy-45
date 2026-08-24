package ns

import "tunnelops/internal/store"

// Registry persists tunnels and exposes them to the console.
type Registry struct {
	st *store.Store
}

// NewRegistry creates a Registry over the shared Store.
func NewRegistry(st *store.Store) *Registry {
	return &Registry{st: st}
}

func (r *Registry) path(id string) string {
	return "ns/tunnels/" + id + ".json"
}

// SaveTunnel persists a tunnel.
func (r *Registry) SaveTunnel(t Tunnel) error {
	return r.st.WriteJSON(r.path(t.ID), t)
}

// LoadTunnel reads a tunnel by id.
func (r *Registry) LoadTunnel(id string) (Tunnel, error) {
	var t Tunnel
	err := r.st.ReadJSON(r.path(id), &t)
	return t, err
}

// ListTunnels returns all persisted tunnels.
func (r *Registry) ListTunnels() ([]Tunnel, error) {
	ids, err := r.st.ListFiles("ns/tunnels")
	if err != nil {
		return nil, err
	}
	var out []Tunnel
	for _, id := range ids {
		t, err := r.LoadTunnel(id)
		if err != nil {
			continue
		}
		out = append(out, t)
	}
	return out, nil
}
