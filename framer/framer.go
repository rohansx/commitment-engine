// Package framer generates draft nudge messages for at-risk commitments.
//
// v0.2.0: Full implementation with tone selection, template rendering, and
// citation injection. All messages are drafted for human approval — the engine
// never sends messages directly.
//
// Tone selection rules (derived from nudging-system.md):
//
//	urgency=immediate          → escalation
//	type=dependency            → dependency_alert
//	level=overdue or critical  → direct
//	default                    → check_in (gentle)
package framer

import (
	"context"
	"time"

	"github.com/google/uuid"
	commitment "github.com/rohansx/commitment-engine"
)

// Framer drafts intervention nudges for at-risk commitments.
type Framer interface {
	// Frame generates one or more nudge drafts for the given commitment.
	// The nudges are returned for human approval — never sent automatically.
	Frame(ctx context.Context, c *commitment.Commitment, risk commitment.RiskAssessment, timing commitment.TimingDecision) []commitment.Nudge
}

// realFramer is the v0.2.0 implementation.
type realFramer struct{}

// New returns the framer implementation.
func New() Framer {
	return &realFramer{}
}

// Frame selects the appropriate tone, renders a draft, injects citations, and
// returns a single Nudge ready for human review.
func (f *realFramer) Frame(_ context.Context, c *commitment.Commitment, risk commitment.RiskAssessment, td commitment.TimingDecision) []commitment.Nudge {
	tone := selectTone(c, risk, td)

	tmpl, ok := templates[tone]
	if !ok {
		tone = "check_in"
		tmpl = templates["check_in"]
	}

	return []commitment.Nudge{{
		ID:           uuid.New().String(),
		CommitmentID: c.ID,
		Draft:        tmpl(c, risk),
		Rationale:    toneRationale(tone, risk),
		Tone:         tone,
		Recipient:    c.Owner,
		Channel:      "slack_dm",
		Urgency:      td.Urgency,
		Citations:    buildCitations(c, risk),
		Status:       "drafted",
		CreatedAt:    time.Now(),
	}}
}

// selectTone picks the appropriate tone based on commitment type, risk level,
// and timing urgency.
func selectTone(c *commitment.Commitment, risk commitment.RiskAssessment, td commitment.TimingDecision) string {
	// Immediate urgency always warrants stakeholder escalation.
	if td.Urgency == "immediate" {
		return "escalation"
	}
	// Dependency-type commitments get an informational cross-team alert.
	if c.Type == commitment.CommitmentDependency {
		return "dependency_alert"
	}
	// Overdue or critical → direct follow-up.
	if risk.Level == "overdue" || risk.Level == "critical" {
		return "direct"
	}
	// Default: gentle check-in.
	return "check_in"
}

// buildCitations creates citations from the commitment's evidence and risk
// assessment for injection into the nudge draft.
func buildCitations(c *commitment.Commitment, risk commitment.RiskAssessment) []commitment.Citation {
	var citations []commitment.Citation

	// Cite the most recent supporting evidence to back the commitment claim.
	var mostRecent *commitment.Evidence
	for i := range c.Evidence {
		ev := &c.Evidence[i]
		if ev.Sentiment == "supports" && (mostRecent == nil || ev.Timestamp.After(mostRecent.Timestamp)) {
			mostRecent = ev
		}
	}
	if mostRecent != nil && mostRecent.SourceURL != "" {
		citations = append(citations, commitment.Citation{
			Claim:      "commitment confirmed",
			SourceURL:  mostRecent.SourceURL,
			SourceType: mostRecent.SourceType,
			Label:      mostRecent.Snippet,
			Timestamp:  mostRecent.Timestamp,
		})
	}

	// Include any citations already compiled by the risk scorer.
	citations = append(citations, risk.Citations...)

	return citations
}
