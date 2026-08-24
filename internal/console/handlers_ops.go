package console

import (
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"tunnelops/internal/audit"
	"tunnelops/internal/patrol"
)

func (a *API) handleListPatrols(w http.ResponseWriter, r *http.Request) {
	zoneID := r.URL.Query().Get("zone")
	records, err := a.deps.Patrols.List(zoneID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	ongoing := 0
	if zoneID != "" {
		ongoing, err = a.deps.Patrols.OngoingCount(zoneID)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"records": records, "ongoing": ongoing})
}

func (a *API) handleStartPatrol(w http.ResponseWriter, r *http.Request) {
	var req patrolRequest
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	rec, err := a.deps.Patrols.Start(req.ZoneID, req.Inspector)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusCreated, rec)
}

func (a *API) handleFinishPatrol(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req patrolRequest
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	rec, err := a.deps.Patrols.Finish(id, req.Findings)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, rec)
}

func (a *API) handlePatrolsDue(w http.ResponseWriter, r *http.Request) {
	zoneID := r.URL.Query().Get("zone")
	hour, _ := strconv.Atoi(r.URL.Query().Get("hour"))
	schedules, err := a.deps.PatrolScheduler.Due(zoneID, hour)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, schedules)
}

func (a *API) handleAddPatrolSchedule(w http.ResponseWriter, r *http.Request) {
	var req patrolScheduleRequest
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	sch := patrol.Schedule{ID: req.ID, ZoneID: req.ZoneID, Hour: req.Hour, Inspector: req.Inspector}
	if err := a.deps.PatrolScheduler.Add(sch); err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusCreated, sch)
}

func (a *API) handleQuota(w http.ResponseWriter, r *http.Request) {
	zoneID := chi.URLParam(r, "zone")
	remaining, err := a.deps.Quota.Remaining(zoneID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	available, err := a.deps.Quota.Check(zoneID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, quotaResponse{ZoneID: zoneID, Remaining: remaining, Available: available})
}

func (a *API) handleQuotaReset(w http.ResponseWriter, r *http.Request) {
	zoneID := chi.URLParam(r, "zone")
	if err := a.deps.Quota.ResetDay(time.Now().Format("2006-01-02")); err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"zone_id": zoneID, "status": "reset"})
}

func (a *API) handleAudit(w http.ResponseWriter, r *http.Request) {
	zoneID := r.URL.Query().Get("zone")
	fromRaw := r.URL.Query().Get("from")
	toRaw := r.URL.Query().Get("to")
	if fromRaw != "" && toRaw != "" {
		from, errFrom := time.Parse(time.RFC3339, fromRaw)
		to, errTo := time.Parse(time.RFC3339, toRaw)
		if errFrom != nil || errTo != nil {
			writeErr(w, http.StatusBadRequest, errFrom)
			return
		}
		entries, err := a.deps.Audit.Between(from, to)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, entries)
		return
	}
	entries, err := a.deps.Audit.List(zoneID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, entries)
}

func (a *API) handleAuditLatest(w http.ResponseWriter, r *http.Request) {
	zoneID := r.URL.Query().Get("zone")
	source := r.URL.Query().Get("source")
	entry, ok, err := a.deps.Audit.Latest(zoneID, source)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	if !ok {
		writeErr(w, http.StatusNotFound, audit.ErrNoEntry)
		return
	}
	writeJSON(w, http.StatusOK, auditEntryView{
		ID: entry.ID, At: entry.At, Source: entry.Source,
		ZoneID: entry.ZoneID, Action: entry.Action, Detail: entry.Detail,
	})
}

func (a *API) handleHealth(w http.ResponseWriter, r *http.Request) {
	zoneID := chi.URLParam(r, "zone")
	report, err := a.deps.Health.Collect(zoneID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"report": report, "healthy": report.Healthy()})
}
