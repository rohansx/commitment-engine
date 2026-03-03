package timing

import "time"

// Clock provides the current time. Exists so tests can inject a fixed instant
// without relying on the system clock.
type Clock interface {
	Now() time.Time
}

// realClock delegates to time.Now().
type realClock struct{}

func (realClock) Now() time.Time { return time.Now() }

// MockClock always returns a fixed instant, making time-dependent tests
// deterministic.
type MockClock struct {
	T time.Time
}

// Now returns the fixed instant.
func (m MockClock) Now() time.Time { return m.T }
