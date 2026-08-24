package fan

// Arbitrator resolves conflicts between ventilation strategy and fire linkage.
type Arbitrator struct{}

// NewArbitrator creates an Arbitrator.
func NewArbitrator() *Arbitrator {
	return &Arbitrator{}
}

// Arbitrate returns the winning direction. Fire linkage always wins while a
// fire is active so smoke exhaust cannot be overridden by normal ventilation.
func (a *Arbitrator) Arbitrate(ventilation, fire Direction, fireActive bool) Direction {
	if fireActive {
		return fire
	}
	return ventilation
}
