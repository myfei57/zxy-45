package co

import "time"

// Clock supplies the current time to time-driven components.
type Clock interface {
	Now() time.Time
}

// SystemClock reads the wall clock.
type SystemClock struct{}

// Now returns the current time.
func (SystemClock) Now() time.Time {
	return time.Now()
}

// FixedClock is a deterministic clock for scheduling tests and drills.
type FixedClock struct {
	now time.Time
}

// NewFixedClock creates a clock frozen at t.
func NewFixedClock(t time.Time) *FixedClock {
	return &FixedClock{now: t}
}

// Now returns the frozen instant.
func (f *FixedClock) Now() time.Time {
	return f.now
}
