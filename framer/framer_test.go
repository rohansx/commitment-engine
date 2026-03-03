package framer_test

import (
	"context"
	"strings"
	"testing"
	"time"

	commitment "github.com/rohansx/commitment-engine"
	"github.com/rohansx/commitment-engine/framer"
)

var ctx = context.Background()

func makeCommitment(id, owner string, ctype commitment.CommitmentType, deadline *time.Time) *commitment.Commitment {
	return &commitment.Commitment{
		ID:        id,
		Statement: "ship the payments API",
		Owner:     owner,
		Type:      ctype,
		Deadline:  deadline,
	}
}

func makeTiming(urgency, surfaceIn string) commitment.TimingDecision {
	return commitment.TimingDecision{
		ShouldSurface: true,
		SurfaceIn:     surfaceIn,
		Urgency:       urgency,
	}
}

func TestFramer_CheckIn_AtRisk(t *testing.T) {
	f := framer.New()
	deadline := time.Now().Add(7 * 24 * time.Hour)
	c := makeCommitment("c-001", "alex", commitment.CommitmentHard, &deadline)
	risk := commitment.RiskAssessment{Score: 45, Level: "at_risk"}
	td := makeTiming("today", "today_brief")

	nudges := f.Frame(ctx, c, risk, td)

	if len(nudges) != 1 {
		t.Fatalf("expected 1 nudge, got %d", len(nudges))
	}
	n := nudges[0]
	if n.Tone != "check_in" {
		t.Errorf("expected tone=check_in, got %q", n.Tone)
	}
	if n.Status != "drafted" {
		t.Errorf("expected status=drafted, got %q", n.Status)
	}
	if n.CommitmentID != "c-001" {
		t.Errorf("expected CommitmentID=c-001, got %q", n.CommitmentID)
	}
	if n.Draft == "" {
		t.Error("expected non-empty draft")
	}
	if !strings.Contains(n.Draft, "alex") {
		t.Errorf("expected draft to contain owner %q, got %q", "alex", n.Draft)
	}
	if !strings.Contains(n.Draft, "ship the payments API") {
		t.Errorf("expected draft to contain statement, got %q", n.Draft)
	}
}

func TestFramer_Direct_Overdue(t *testing.T) {
	f := framer.New()
	deadline := time.Now().Add(-2 * 24 * time.Hour) // past deadline
	c := makeCommitment("c-002", "sarah", commitment.CommitmentHard, &deadline)
	risk := commitment.RiskAssessment{Score: 70, Level: "overdue"}
	td := makeTiming("this_week", "this_week")

	nudges := f.Frame(ctx, c, risk, td)

	if len(nudges) != 1 {
		t.Fatalf("expected 1 nudge, got %d", len(nudges))
	}
	n := nudges[0]
	if n.Tone != "direct" {
		t.Errorf("expected tone=direct for overdue, got %q", n.Tone)
	}
	if !strings.Contains(n.Draft, "sarah") {
		t.Errorf("expected draft to contain owner, got %q", n.Draft)
	}
	if !strings.Contains(n.Draft, "overdue") {
		t.Errorf("expected draft to mention risk level, got %q", n.Draft)
	}
}

func TestFramer_Direct_Critical(t *testing.T) {
	f := framer.New()
	c := makeCommitment("c-003", "james", commitment.CommitmentHard, nil)
	risk := commitment.RiskAssessment{Score: 85, Level: "critical"}
	td := makeTiming("this_week", "this_week") // not immediate

	nudges := f.Frame(ctx, c, risk, td)

	if len(nudges) != 1 {
		t.Fatalf("expected 1 nudge, got %d", len(nudges))
	}
	if nudges[0].Tone != "direct" {
		t.Errorf("expected tone=direct for critical, got %q", nudges[0].Tone)
	}
}

func TestFramer_Escalation_ImmediateUrgency(t *testing.T) {
	f := framer.New()
	c := makeCommitment("c-004", "alex", commitment.CommitmentHard, nil)
	c.Stakeholders = []string{"pm", "cto"}
	risk := commitment.RiskAssessment{Score: 90, Level: "critical"}
	td := makeTiming("immediate", "now")

	nudges := f.Frame(ctx, c, risk, td)

	if len(nudges) != 1 {
		t.Fatalf("expected 1 nudge, got %d", len(nudges))
	}
	n := nudges[0]
	if n.Tone != "escalation" {
		t.Errorf("expected tone=escalation for immediate urgency, got %q", n.Tone)
	}
	if !strings.Contains(n.Draft, "pm") && !strings.Contains(n.Draft, "cto") {
		t.Errorf("expected draft to mention stakeholders, got %q", n.Draft)
	}
}

func TestFramer_DependencyAlert(t *testing.T) {
	f := framer.New()
	c := makeCommitment("c-005", "james", commitment.CommitmentDependency, nil)
	risk := commitment.RiskAssessment{Score: 50, Level: "at_risk"}
	td := makeTiming("today", "today_brief")

	nudges := f.Frame(ctx, c, risk, td)

	if len(nudges) != 1 {
		t.Fatalf("expected 1 nudge, got %d", len(nudges))
	}
	if nudges[0].Tone != "dependency_alert" {
		t.Errorf("expected tone=dependency_alert, got %q", nudges[0].Tone)
	}
	if !strings.Contains(nudges[0].Draft, "blocked") {
		t.Errorf("expected draft to mention blocking, got %q", nudges[0].Draft)
	}
}

func TestFramer_CitationFromEvidence(t *testing.T) {
	f := framer.New()
	c := makeCommitment("c-006", "alex", commitment.CommitmentHard, nil)
	c.Evidence = []commitment.Evidence{
		{
			ID:         "ev-1",
			SourceType: "slack",
			SourceURL:  "https://slack.com/archives/C123/p001",
			Snippet:    "I'll ship the payments API by March 15",
			Sentiment:  "supports",
			Timestamp:  time.Now().Add(-2 * time.Hour),
		},
	}
	risk := commitment.RiskAssessment{Score: 45, Level: "at_risk"}
	td := makeTiming("today", "today_brief")

	nudges := f.Frame(ctx, c, risk, td)

	if len(nudges) != 1 {
		t.Fatalf("expected 1 nudge, got %d", len(nudges))
	}
	n := nudges[0]
	if len(n.Citations) == 0 {
		t.Error("expected citations to be populated from evidence")
	}
	found := false
	for _, cit := range n.Citations {
		if cit.SourceURL == "https://slack.com/archives/C123/p001" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected citation with evidence SourceURL, got %v", n.Citations)
	}
}

func TestFramer_NoCitations_WhenNoEvidence(t *testing.T) {
	f := framer.New()
	c := makeCommitment("c-007", "alex", commitment.CommitmentHard, nil)
	// No evidence, no risk citations.
	risk := commitment.RiskAssessment{Score: 45, Level: "at_risk"}
	td := makeTiming("today", "today_brief")

	nudges := f.Frame(ctx, c, risk, td)

	if len(nudges) != 1 {
		t.Fatalf("expected 1 nudge, got %d", len(nudges))
	}
	// Citations may be nil or empty — both are acceptable.
	n := nudges[0]
	if len(n.Citations) != 0 {
		t.Errorf("expected no citations with no evidence, got %v", n.Citations)
	}
}

func TestFramer_NoOwner_Fallback(t *testing.T) {
	f := framer.New()
	c := makeCommitment("c-008", "", commitment.CommitmentHard, nil)
	risk := commitment.RiskAssessment{Score: 45, Level: "at_risk"}
	td := makeTiming("today", "today_brief")

	nudges := f.Frame(ctx, c, risk, td)

	if len(nudges) != 1 {
		t.Fatalf("expected 1 nudge, got %d", len(nudges))
	}
	n := nudges[0]
	if n.Draft == "" {
		t.Error("expected non-empty draft even when owner is empty")
	}
	if !strings.Contains(n.Draft, "team") {
		t.Errorf("expected fallback to 'team' when owner is empty, got %q", n.Draft)
	}
}

func TestFramer_DeadlineIncludedInDraft(t *testing.T) {
	f := framer.New()
	deadline := time.Date(2026, 3, 15, 0, 0, 0, 0, time.UTC)
	c := makeCommitment("c-009", "alex", commitment.CommitmentHard, &deadline)
	risk := commitment.RiskAssessment{Score: 45, Level: "at_risk"}
	td := makeTiming("today", "today_brief")

	nudges := f.Frame(ctx, c, risk, td)

	if len(nudges) != 1 {
		t.Fatalf("expected 1 nudge, got %d", len(nudges))
	}
	if !strings.Contains(nudges[0].Draft, "March 15") {
		t.Errorf("expected deadline in draft, got %q", nudges[0].Draft)
	}
}

func TestFramer_NudgeFieldsPopulated(t *testing.T) {
	f := framer.New()
	c := makeCommitment("c-010", "alex", commitment.CommitmentHard, nil)
	risk := commitment.RiskAssessment{Score: 45, Level: "at_risk"}
	td := makeTiming("today", "today_brief")

	nudges := f.Frame(ctx, c, risk, td)

	n := nudges[0]
	if n.ID == "" {
		t.Error("expected non-empty ID")
	}
	if n.Rationale == "" {
		t.Error("expected non-empty Rationale")
	}
	if n.Urgency == "" {
		t.Error("expected non-empty Urgency")
	}
	if n.CreatedAt.IsZero() {
		t.Error("expected non-zero CreatedAt")
	}
}
