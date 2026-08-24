package device

// Equipment statuses.
const (
	StatusNormal      = "normal"
	StatusFault       = "fault"
	StatusMaintenance = "maintenance"
)

// ValidTransition reports whether a status change is allowed.
func ValidTransition(from, to string) bool {
	switch from {
	case StatusNormal:
		return to == StatusFault || to == StatusMaintenance
	case StatusFault:
		return to == StatusNormal || to == StatusMaintenance
	case StatusMaintenance:
		return to == StatusNormal
	}
	return false
}
