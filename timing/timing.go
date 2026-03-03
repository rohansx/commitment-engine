// Package timing defines the Timer interface and a stub implementation.
//
// Full timing logic (cooldown windows, quiet hours, escalation rules) is
// planned for v0.2.0. The stub always returns ShouldSurface=false so the
// engine can be used without timing logic today.
package timing

import (
	commitment "github.com/cosassistant/commitment-engine"
)

// Timer decides when to surface information about a commitment.
type Timer interface {
	// Decide returns a TimingDecision for the given commitment, risk, and nudge
	// history.
	Decide(c *commitment.Commitment, risk commitment.RiskAssessment, history []commitment.Nudge) commitment.TimingDecision
}

// stubTimer is the v0.1.0 stub.
type stubTimer struct{}

// New returns the stub timer. Replace with a real implementation in v0.2.0.
func New() Timer {
	return &stubTimer{}
}

// Decide always returns wait — timing engine not yet implemented.
func (s *stubTimer) Decide(_ *commitment.Commitment, _ commitment.RiskAssessment, _ []commitment.Nudge) commitment.TimingDecision {
	return commitment.TimingDecision{
		ShouldSurface: false,
		SurfaceIn:     "wait",
		Urgency:       "monitor",
		Reason:        "timing engine not yet implemented (v0.2.0)",
	}
}
