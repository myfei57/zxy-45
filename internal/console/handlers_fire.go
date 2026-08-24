package console

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"tunnelops/internal/fire"
)

func (a *API) handleRegisterDetector(w http.ResponseWriter, r *http.Request) {
	var req detectorRequest
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	zoneID, err := a.deps.Fire.RegisterDetector(fire.Detector{ID: req.ID, Name: req.Name, Meter: req.Meter})
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": req.ID, "zone_id": zoneID})
}

func (a *API) handleReportAlarm(w http.ResponseWriter, r *http.Request) {
	var req alarmRequest
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	alarm, err := a.deps.Fire.ReportAlarm(req.DetectorID)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusCreated, alarm)
}

func (a *API) handleConfirm(w http.ResponseWriter, r *http.Request) {
	var req zoneRequest
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	plan, err := a.deps.Fire.Confirm(req.ZoneID)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, plan)
}

func (a *API) handleClear(w http.ResponseWriter, r *http.Request) {
	var req zoneRequest
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	if err := a.deps.Fire.Clear(req.ZoneID); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"zone_id": req.ZoneID, "status": "cleared"})
}

func (a *API) handleRetry(w http.ResponseWriter, r *http.Request) {
	var req zoneRequest
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	sent, err := a.deps.Retry.Retry(req.ZoneID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"sent": sent})
}

func (a *API) handleLinkageZones(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, a.deps.Fire.LinkageZones())
}

func (a *API) handleFireStatus(w http.ResponseWriter, r *http.Request) {
	zoneID := chi.URLParam(r, "zone")
	alarm, hasAlarm, err := a.deps.Fire.ActiveAlarm(zoneID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	confirmation, hasConfirmed, err := a.deps.Fire.Confirmed(zoneID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	resp := fireStatusResponse{
		ZoneID:        zoneID,
		HasAlarm:      hasAlarm,
		HasConfirmed:  hasConfirmed,
		PlanPersisted: a.deps.Fire.PlanPersisted(zoneID),
	}
	if hasAlarm {
		resp.Alarm = alarm
	}
	if hasConfirmed {
		resp.Confirmation = confirmation
	}
	writeJSON(w, http.StatusOK, resp)
}

func (a *API) handleLaneGet(w http.ResponseWriter, r *http.Request) {
	zoneID := chi.URLParam(r, "zone")
	ind, err := a.deps.Lanes.Get(zoneID)
	if err != nil {
		writeErr(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, laneStatusResponse{
		Indicator:    ind,
		PendingCount: a.deps.Lanes.PendingCount(zoneID),
	})
}

func (a *API) handleLaneUpdate(w http.ResponseWriter, r *http.Request) {
	zoneID := chi.URLParam(r, "zone")
	var req laneUpdateRequest
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	ind, err := a.deps.Lanes.Update(zoneID, req.State)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, ind)
}

func (a *API) handleLaneFlush(w http.ResponseWriter, r *http.Request) {
	zoneID := chi.URLParam(r, "zone")
	applied, err := a.deps.Lanes.FlushPending(zoneID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"applied": applied})
}

func (a *API) handleListLights(w http.ResponseWriter, r *http.Request) {
	zoneID := r.URL.Query().Get("zone")
	groups, err := a.deps.Lights.ListGroups(zoneID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	brightness, err := a.deps.Lights.GroupBrightness(zoneID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"groups": groups, "brightness": brightness})
}

func (a *API) handleLightApply(w http.ResponseWriter, r *http.Request) {
	if err := a.deps.Lights.Apply(); err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "applied"})
}

func (a *API) handleCircuitState(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req circuitRequest
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	if err := a.deps.Lights.SetCircuit(id, req.State); err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"id": id, "state": req.State})
}
