package console_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"tunnelops/internal/audit"
	"tunnelops/internal/console"
	"tunnelops/internal/device"
	"tunnelops/internal/ns"
	"tunnelops/internal/store"
)

func newTestAPI(t *testing.T) http.Handler {
	t.Helper()
	st := store.New(t.TempDir())
	a := audit.NewService(st)
	tunnels := ns.NewRegistry(st)
	tunnel := ns.NewTunnel("t1", "测试隧道")
	if err := tunnel.AddZone("z1", "进口段", 0, 100); err != nil {
		t.Fatal(err)
	}
	if err := tunnels.SaveTunnel(*tunnel); err != nil {
		t.Fatal(err)
	}
	devices := device.NewRegistry(st)
	if err := devices.Register(device.New("f1", device.KindFan, "风机1", "z1")); err != nil {
		t.Fatal(err)
	}
	api := console.NewAPI(console.Deps{
		Store: st, Tunnels: tunnels, Devices: devices, Audit: a,
	})
	return api.Router()
}

func TestHealthz(t *testing.T) {
	handler := newTestAPI(t)
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["status"] != "ok" {
		t.Fatalf("body = %v", body)
	}
}

func TestDevicesEndpoint(t *testing.T) {
	handler := newTestAPI(t)
	req := httptest.NewRequest(http.MethodGet, "/api/devices", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
	var devices []device.Device
	if err := json.Unmarshal(rec.Body.Bytes(), &devices); err != nil {
		t.Fatal(err)
	}
	if len(devices) != 1 {
		t.Fatalf("devices = %d", len(devices))
	}
}

func TestTunnelsEndpoint(t *testing.T) {
	handler := newTestAPI(t)
	req := httptest.NewRequest(http.MethodGet, "/api/tunnels", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var tunnels []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &tunnels); err != nil {
		t.Fatal(err)
	}
	if len(tunnels) != 1 {
		t.Fatalf("tunnels = %d", len(tunnels))
	}
}
