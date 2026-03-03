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
	// nc carries relationship and delivery context used for tone selection.
	// The nudges are returned for human approval — never sent automatically.
	Frame(ctx context.Context, c *commitment.Commitment, risk commitment.RiskAssessment, timing commitment.TimingDecision, nc commitment.NudgeContext) []commitment.Nudge
}

// realFramer is the v0.2.0 implementation.
type realFramer struct{}

// New returns the framer implementation.
func New() Framer {
	return &realFramer{}
}

// Frame selects the appropriate tone, renders a draft, injects citations, and
// returns a single Nudge ready for human review.
func (f *realFramer) Frame(_ context.Context, c *commitment.Commitment, risk commitment.RiskAssessment, td commitment.TimingDecision, nc commitment.NudgeContext) []commitment.Nudge {
	tone := selectTone(c, risk, td, nc)

	tmpl, ok := templates[tone]
	if !ok {
		tone = "check_in"
		tmpl = templates["check_in"]
	}

	channel := nc.Channel
	if channel == "" {
		channel = "slack_dm"
	}

	return []commitment.Nudge{{
		ID:           uuid.New().String(),
		CommitmentID: c.ID,
		Draft:        tmpl(c, risk),
		Rationale:    toneRationale(tone, risk),
		Tone:         tone,
		Recipient:    c.Owner,
		Channel:      channel,
		Urgency:      td.Urgency,
		Citations:    buildCitations(c, risk),
		Status:       "drafted",
		CreatedAt:    time.Now(),
	}}
}

// selectTone picks the appropriate tone from the nudging-system tone table:
//
//	urgency=immediate          → escalation  (always, regardless of other factors)
//	prior_nudges >= 2          → escalation
//	relationship=broadcast     → update
//	relationship=cross_team + dependency → dependency_alert
//	type=dependency            → dependency_alert
//	prior_nudges=1 + manager   → direct
//	level=overdue or critical  → direct
//	default                    → check_in (gentle)
func selectTone(c *commitment.Commitment, risk commitment.RiskAssessment, td commitment.TimingDecision, nc commitment.NudgeContext) string {
	// Immediate urgency always warrants stakeholder escalation.
	if td.Urgency == "immediate" {
		return "escalation"
	}
	// Repeated nudging without response → escalate to stakeholders.
	if nc.PriorNudges >= 2 {
		return "escalation"
	}
	// Broadcast channel → neutral status update.
	if nc.Relationship == "broadcast" {
		return "update"
	}
	// Cross-team sender + dependency type → informational alert.
	if nc.Relationship == "cross_team" && c.Type == commitment.CommitmentDependency {
		return "dependency_alert"
	}
	// Dependency type (any relationship) → informational alert.
	if c.Type == commitment.CommitmentDependency {
		return "dependency_alert"
	}
	// Second nudge from a manager → upgrade to direct.
	if nc.PriorNudges == 1 && nc.Relationship == "manager" {
		return "direct"
	}
	// Overdue or critical → direct follow-up.
	if risk.Level == "overdue" || risk.Level == "critical" {
		return "direct"
	}
	// Default: gentle check-in (first nudge, peer relationship, at_risk).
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
