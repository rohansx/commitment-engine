// Package framer defines the Framer interface and a stub implementation.
//
// Full nudge generation (tone selection, relationship-aware drafting, citation
// injection) is planned for v0.2.0. The stub returns an empty Nudge slice so
// the engine pipeline is complete without framing logic.
package framer

import (
	"context"

	commitment "github.com/cosassistant/commitment-engine"
)

// Framer drafts intervention nudges for at-risk commitments.
type Framer interface {
	// Frame generates one or more nudge drafts for the given commitment.
	// The nudges are returned for human approval — never sent automatically.
	Frame(ctx context.Context, c *commitment.Commitment, risk commitment.RiskAssessment, timing commitment.TimingDecision) []commitment.Nudge
}

// stubFramer is the v0.1.0 stub.
type stubFramer struct{}

// New returns the stub framer. Replace with a real implementation in v0.2.0.
func New() Framer {
	return &stubFramer{}
}

// Frame always returns an empty slice — framing engine not yet implemented.
func (s *stubFramer) Frame(_ context.Context, _ *commitment.Commitment, _ commitment.RiskAssessment, _ commitment.TimingDecision) []commitment.Nudge {
	return []commitment.Nudge{}
}
