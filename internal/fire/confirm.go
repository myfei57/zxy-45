package fire

import (
	"errors"
	"time"

	"tunnelops/internal/audit"
	"tunnelops/internal/fan"
	"tunnelops/internal/lane"
	"tunnelops/internal/store"
)

// ErrNoActiveAlarm is returned when confirming a zone without an alarm.
var ErrNoActiveAlarm = errors.New("fire: no active alarm in zone")

// Service coordinates alarms, linkage plans and confirmations.
type Service struct {
	st            *store.Store
	resolver      *ZoneResolver
	fans          *fan.Controller
	lanes         *lane.Controller
	audit         *audit.Service
	plans         *store.PlanStore
	confirmations *store.RecordStore
	alarms        *store.RecordStore
	detectors     *DetectorRegistry
	activeAlarms  map[string]string
	confirmed     map[string]string
	linkages      map[string]bool
}

// NewService wires the fire service.
func NewService(st *store.Store, resolver *ZoneResolver, fans *fan.Controller, lanes *lane.Controller, a *audit.Service, detectors *DetectorRegistry) *Service {
	return &Service{
		st:            st,
		resolver:      resolver,
		fans:          fans,
		lanes:         lanes,
		audit:         a,
		plans:         store.NewPlanStore(st),
		confirmations: store.NewRecordStore(st),
		alarms:        store.NewRecordStore(st),
		detectors:     detectors,
		activeAlarms:  make(map[string]string),
		confirmed:     make(map[string]string),
		linkages:      make(map[string]bool),
	}
}

// RegisterDetector attributes a detector to its zone and persists it.
func (s *Service) RegisterDetector(d Detector) (string, error) {
	zone, err := s.resolver.ResolveMeter(d.Meter)
	if err != nil {
		return "", err
	}
	d.ZoneID = zone.ID
	if err := s.detectors.Register(d); err != nil {
		return "", err
	}
	if err := s.resolver.Attach(d.ID, d.Meter); err != nil {
		return "", err
	}
	if _, err := s.audit.Record(audit.SourceFire, zone.ID, "detector-register", d.ID); err != nil {
		return "", err
	}
	return zone.ID, nil
}

// ReportAlarm attributes a detector alarm to its zone and starts the linkage.
func (s *Service) ReportAlarm(detectorID string) (Alarm, error) {
	zoneID, err := s.resolver.Resolve(detectorID)
	if err != nil {
		return Alarm{}, err
	}
	alarm := Alarm{
		ID:         newID(),
		DetectorID: detectorID,
		ZoneID:     zoneID,
		Status:     "active",
		At:         time.Now(),
	}
	if err := s.alarms.Save("fire-alarm", alarm.ID, alarm); err != nil {
		return Alarm{}, err
	}
	s.activeAlarms[zoneID] = alarm.ID
	s.linkages[zoneID] = true
	if _, err := s.audit.Record(audit.SourceFire, zoneID, "alarm", detectorID); err != nil {
		return Alarm{}, err
	}
	return alarm, nil
}

// Confirm persists the linkage plan, records the confirmation, then executes
// the linkage. The confirmation is only written after the plan is durable.
func (s *Service) Confirm(zoneID string) (LinkagePlan, error) {
	alarmID, ok := s.activeAlarms[zoneID]
	if !ok {
		return LinkagePlan{}, ErrNoActiveAlarm
	}
	plan := NewLinkagePlan(zoneID)
	// Persist the linkage plan first; only once it is durable may a
	// confirmation be recorded. A failed plan write must leave no
	// confirmation behind, so the order here is load-bearing.
	if err := s.plans.Save(zoneID, plan); err != nil {
		return LinkagePlan{}, err
	}
	confirmation := Confirmation{ID: newID(), ZoneID: zoneID, AlarmID: alarmID, At: time.Now()}
	if err := s.confirmations.Save("fire-confirmation", confirmation.ID, confirmation); err != nil {
		return LinkagePlan{}, err
	}
	s.confirmed[zoneID] = confirmation.ID
	if err := s.lanes.EnterFireMode(zoneID); err != nil {
		return LinkagePlan{}, err
	}
	fansInZone, err := s.fans.ListByZone(zoneID)
	if err != nil {
		return LinkagePlan{}, err
	}
	for _, f := range fansInZone {
		if err := s.fans.SetDirection(f.ID, fan.DirectionReverse); err != nil {
			return LinkagePlan{}, err
		}
	}
	if err := s.lanes.EmergencySequence(zoneID); err != nil {
		return LinkagePlan{}, err
	}
	s.linkages[zoneID] = true
	if _, err := s.audit.Record(audit.SourceFire, zoneID, "confirm", plan.ID); err != nil {
		return LinkagePlan{}, err
	}
	return plan, nil
}

// ActiveAlarm returns the active alarm of a zone, if any.
func (s *Service) ActiveAlarm(zoneID string) (Alarm, bool, error) {
	alarmID, ok := s.activeAlarms[zoneID]
	if !ok {
		return Alarm{}, false, nil
	}
	if !s.alarms.Exists("fire-alarm", alarmID) {
		return Alarm{}, false, nil
	}
	var alarm Alarm
	if err := s.alarms.Load("fire-alarm", alarmID, &alarm); err != nil {
		return Alarm{}, false, err
	}
	return alarm, true, nil
}

// Confirmed returns the latest confirmation of a zone, if one was recorded.
func (s *Service) Confirmed(zoneID string) (Confirmation, bool, error) {
	confirmationID, ok := s.confirmed[zoneID]
	if !ok {
		return Confirmation{}, false, nil
	}
	var conf Confirmation
	if err := s.confirmations.Load("fire-confirmation", confirmationID, &conf); err != nil {
		return Confirmation{}, false, err
	}
	return conf, true, nil
}

// PlanPersisted reports whether the linkage plan of a zone is durable.
func (s *Service) PlanPersisted(zoneID string) bool {
	return s.plans.Exists(zoneID)
}

// LinkageZones returns the zones whose linkage is active.
func (s *Service) LinkageZones() []string {
	var out []string
	for zoneID, active := range s.linkages {
		if active {
			out = append(out, zoneID)
		}
	}
	return out
}
