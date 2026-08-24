package console

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"tunnelops/internal/co"
	"tunnelops/internal/device"
	"tunnelops/internal/fan"
	"tunnelops/internal/ns"
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("console: encode response: %v", err)
	}
}

func writeErr(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

func decodeJSON(r *http.Request, v any) error {
	return json.NewDecoder(r.Body).Decode(v)
}

func (a *API) handleHealthz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, healthResponse{Status: "ok"})
}

func (a *API) handleListTunnels(w http.ResponseWriter, r *http.Request) {
	tunnels, err := a.deps.Tunnels.ListTunnels()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	type tunnelView struct {
		ns.Tunnel
		ZoneCount int `json:"zone_count"`
	}
	views := make([]tunnelView, 0, len(tunnels))
	for _, t := range tunnels {
		views = append(views, tunnelView{Tunnel: t, ZoneCount: t.ZoneCount()})
	}
	writeJSON(w, http.StatusOK, views)
}

func (a *API) handleCreateTunnel(w http.ResponseWriter, r *http.Request) {
	var req tunnelCreateRequest
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	t := ns.NewTunnel(req.ID, req.Name)
	for _, z := range req.Zones {
		if err := t.AddZone(z.ID, z.Name, z.StartMeter, z.EndMeter); err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
	}
	if err := a.deps.Tunnels.SaveTunnel(*t); err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusCreated, t)
}

func (a *API) handleListDevices(w http.ResponseWriter, r *http.Request) {
	zoneID := r.URL.Query().Get("zone")
	var (
		devices []device.Device
		err     error
	)
	if zoneID != "" {
		devices, err = a.deps.Devices.ListByZone(zoneID)
	} else {
		devices, err = a.deps.Devices.List()
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, devices)
}

func (a *API) handleDeviceStats(w http.ResponseWriter, r *http.Request) {
	stats := map[string]int{}
	for _, kind := range []string{
		device.KindFan, device.KindCoSensor, device.KindFireDetector,
		device.KindLaneIndicator, device.KindLightGroup, device.KindPump,
	} {
		n, err := a.deps.Devices.CountByKind(kind)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		stats[kind] = n
	}
	writeJSON(w, http.StatusOK, stats)
}

func (a *API) handleCreateDevice(w http.ResponseWriter, r *http.Request) {
	var req deviceRequest
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	d := device.New(req.ID, req.Kind, req.Name, req.ZoneID)
	if err := a.deps.Devices.Register(d); err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusCreated, d)
}

func (a *API) handleSetDeviceStatus(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req statusRequest
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	d, err := a.deps.Devices.SetStatus(id, req.Status)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}

func (a *API) handleDeviceFault(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req faultRequest
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	d, err := a.deps.Devices.SetFault(id, req.Code)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}

func (a *API) handleSample(w http.ResponseWriter, r *http.Request) {
	sensorID := chi.URLParam(r, "id")
	var req sampleRequest
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	at := time.Now()
	if req.At != "" {
		parsed, err := time.Parse(time.RFC3339, req.At)
		if err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		at = parsed
	}
	sensor, err := a.deps.Sensors.Get(sensorID)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	rec, err := a.deps.Sampler.Sample(sensor.ZoneID, sensorID, co.RawSample{Raw: req.Raw, At: at})
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusCreated, rec)
}

func (a *API) handleLatestSample(w http.ResponseWriter, r *http.Request) {
	zoneID := chi.URLParam(r, "id")
	rec, err := a.deps.Sampler.Latest(zoneID)
	if err != nil {
		writeErr(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, rec)
}

func (a *API) handleSampleHistory(w http.ResponseWriter, r *http.Request) {
	zoneID := chi.URLParam(r, "id")
	limit := 20
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			limit = parsed
		}
	}
	records, err := a.deps.Sampler.History(zoneID, limit)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, records)
}

func (a *API) handleCalibrate(w http.ResponseWriter, r *http.Request) {
	zoneID := chi.URLParam(r, "id")
	var req calibrationRequest
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	cal, err := a.deps.Calibrator.Calibrate(zoneID, req.Slope, req.Offset)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, cal)
}

func (a *API) handleTriggerVentilation(w http.ResponseWriter, r *http.Request) {
	zoneID := chi.URLParam(r, "id")
	started, err := a.deps.Evaluator.TriggerVentilation(zoneID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"started": started})
}

func (a *API) handleVentilationDirection(w http.ResponseWriter, r *http.Request) {
	zoneID := chi.URLParam(r, "id")
	var req ventilationDirectionRequest
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	latest, err := a.deps.Sampler.Latest(zoneID)
	if err != nil {
		writeErr(w, http.StatusNotFound, err)
		return
	}
	concentration, err := a.deps.Evaluator.Evaluate(zoneID, co.RawSample{Raw: latest.Raw, At: latest.At})
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	dir := a.deps.Strategy.ResolveDirection(concentration, req.FireActive, fan.Direction(req.FireDirection))
	writeJSON(w, http.StatusOK, map[string]string{"direction": string(dir)})
}

func (a *API) handleListFans(w http.ResponseWriter, r *http.Request) {
	zoneID := r.URL.Query().Get("zone")
	var (
		fans []fan.Fan
		err  error
	)
	if zoneID != "" {
		fans, err = a.deps.Fans.ListByZone(zoneID)
	} else {
		fans, err = a.deps.Fans.ListAll()
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, fans)
}

func (a *API) handleCreateFan(w http.ResponseWriter, r *http.Request) {
	var req fanRequest
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	f := fan.NewFan(req.ID, req.Name, req.ZoneID)
	if err := a.deps.Fans.Register(f); err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusCreated, f)
}

func (a *API) handleGetFan(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	f, err := a.deps.Fans.Get(id)
	if err != nil {
		writeErr(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, f)
}

func (a *API) handleFanStart(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := a.deps.Fans.Start(id); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	state, err := a.deps.Fans.StateOf(id)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"id": id, "state": state})
}

func (a *API) handleFanStop(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := a.deps.Fans.Stop(id); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"id": id, "state": fan.StateStopped})
}

func (a *API) handleFanDirection(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req directionRequest
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	if err := a.deps.Fans.SetDirection(id, fan.Direction(req.Direction)); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	state, err := a.deps.Fans.StateOf(id)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"id": id, "state": state})
}

func (a *API) handleFanFault(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := a.deps.Fans.MarkFault(id); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"id": id, "fault": "true"})
}

func (a *API) handleFanFaultClear(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := a.deps.Fans.ClearFault(id); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"id": id, "fault": "false"})
}

func (a *API) handleFanDirections(w http.ResponseWriter, r *http.Request) {
	zoneID := r.URL.Query().Get("zone")
	limit := 10
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			limit = parsed
		}
	}
	records, err := a.deps.Fans.RecentDirections(zoneID, limit)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, records)
}

func (a *API) handleEnqueueCommand(w http.ResponseWriter, r *http.Request) {
	var req commandRequest
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	rec, err := a.deps.Commands.Enqueue(req.ZoneID, req.TargetID, req.Action)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusCreated, rec)
}

func (a *API) handlePendingCommands(w http.ResponseWriter, r *http.Request) {
	zoneID := r.URL.Query().Get("zone")
	records, err := a.deps.Commands.Pending(zoneID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, records)
}

func (a *API) handleCommandExecutions(w http.ResponseWriter, r *http.Request) {
	zoneID := r.URL.Query().Get("zone")
	action := r.URL.Query().Get("action")
	count, err := a.deps.Commands.ExecutionCount(zoneID, action)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"count": count})
}
