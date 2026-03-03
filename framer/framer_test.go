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

func makeNC(relationship string, priorNudges int) commitment.NudgeContext {
	return commitment.NudgeContext{
		Sender:       "priya",
		Relationship: relationship,
		Channel:      "slack_dm",
		PriorNudges:  priorNudges,
	}
}

// --- Existing tone tests (updated with NudgeContext param) ---

func TestFramer_CheckIn_AtRisk(t *testing.T) {
	f := framer.New()
	deadline := time.Now().Add(7 * 24 * time.Hour)
	c := makeCommitment("c-001", "alex", commitment.CommitmentHard, &deadline)
	risk := commitment.RiskAssessment{Score: 45, Level: "at_risk"}
	td := makeTiming("today", "today_brief")
	nc := makeNC("peer", 0)

	nudges := f.Frame(ctx, c, risk, td, nc)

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
		t.Errorf("expected draft to contain owner, got %q", n.Draft)
	}
	if !strings.Contains(n.Draft, "ship the payments API") {
		t.Errorf("expected draft to contain statement, got %q", n.Draft)
	}
}

func TestFramer_Direct_Overdue(t *testing.T) {
	f := framer.New()
	deadline := time.Now().Add(-2 * 24 * time.Hour)
	c := makeCommitment("c-002", "sarah", commitment.CommitmentHard, &deadline)
	risk := commitment.RiskAssessment{Score: 70, Level: "overdue"}
	td := makeTiming("this_week", "this_week")
	nc := makeNC("peer", 0)

	nudges := f.Frame(ctx, c, risk, td, nc)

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
	td := makeTiming("this_week", "this_week")
	nc := makeNC("peer", 0)

	nudges := f.Frame(ctx, c, risk, td, nc)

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
	nc := makeNC("peer", 0)

	nudges := f.Frame(ctx, c, risk, td, nc)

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
	nc := makeNC("peer", 0)

	nudges := f.Frame(ctx, c, risk, td, nc)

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
	nc := makeNC("peer", 0)

	nudges := f.Frame(ctx, c, risk, td, nc)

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
	risk := commitment.RiskAssessment{Score: 45, Level: "at_risk"}
	td := makeTiming("today", "today_brief")
	nc := makeNC("peer", 0)

	nudges := f.Frame(ctx, c, risk, td, nc)

	if len(nudges) != 1 {
		t.Fatalf("expected 1 nudge, got %d", len(nudges))
	}
	if len(nudges[0].Citations) != 0 {
		t.Errorf("expected no citations with no evidence, got %v", nudges[0].Citations)
	}
}

func TestFramer_NoOwner_Fallback(t *testing.T) {
	f := framer.New()
	c := makeCommitment("c-008", "", commitment.CommitmentHard, nil)
	risk := commitment.RiskAssessment{Score: 45, Level: "at_risk"}
	td := makeTiming("today", "today_brief")
	nc := makeNC("peer", 0)

	nudges := f.Frame(ctx, c, risk, td, nc)

	if len(nudges) != 1 {
		t.Fatalf("expected 1 nudge, got %d", len(nudges))
	}
	if !strings.Contains(nudges[0].Draft, "team") {
		t.Errorf("expected fallback to 'team' when owner is empty, got %q", nudges[0].Draft)
	}
}

func TestFramer_DeadlineIncludedInDraft(t *testing.T) {
	f := framer.New()
	deadline := time.Date(2026, 3, 15, 0, 0, 0, 0, time.UTC)
	c := makeCommitment("c-009", "alex", commitment.CommitmentHard, &deadline)
	risk := commitment.RiskAssessment{Score: 45, Level: "at_risk"}
	td := makeTiming("today", "today_brief")
	nc := makeNC("peer", 0)

	nudges := f.Frame(ctx, c, risk, td, nc)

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
	nc := makeNC("peer", 0)

	nudges := f.Frame(ctx, c, risk, td, nc)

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

// --- New relationship-aware tone tests ---

func TestFramer_Escalation_PriorNudges(t *testing.T) {
	// 2+ prior nudges → escalation regardless of risk level.
	f := framer.New()
	c := makeCommitment("c-011", "alex", commitment.CommitmentHard, nil)
	c.Stakeholders = []string{"cto"}
	risk := commitment.RiskAssessment{Score: 45, Level: "at_risk"}
	td := makeTiming("today", "today_brief")
	nc := makeNC("peer", 2)

	nudges := f.Frame(ctx, c, risk, td, nc)

	if nudges[0].Tone != "escalation" {
		t.Errorf("expected tone=escalation for 2+ prior nudges, got %q", nudges[0].Tone)
	}
}

func TestFramer_Direct_ManagerSecondNudge(t *testing.T) {
	// Manager relationship + 1 prior nudge → direct (upgrade from check_in).
	f := framer.New()
	c := makeCommitment("c-012", "alex", commitment.CommitmentHard, nil)
	risk := commitment.RiskAssessment{Score: 45, Level: "at_risk"}
	td := makeTiming("today", "today_brief")
	nc := makeNC("manager", 1)

	nudges := f.Frame(ctx, c, risk, td, nc)

	if nudges[0].Tone != "direct" {
		t.Errorf("expected tone=direct for manager + 1 prior nudge, got %q", nudges[0].Tone)
	}
}

func TestFramer_CheckIn_PeerSecondNudge(t *testing.T) {
	// Peer + 1 prior nudge → still gentle check_in (not escalated yet).
	f := framer.New()
	c := makeCommitment("c-013", "alex", commitment.CommitmentHard, nil)
	risk := commitment.RiskAssessment{Score: 45, Level: "at_risk"}
	td := makeTiming("today", "today_brief")
	nc := makeNC("peer", 1)

	nudges := f.Frame(ctx, c, risk, td, nc)

	if nudges[0].Tone != "check_in" {
		t.Errorf("expected tone=check_in for peer + 1 prior nudge, got %q", nudges[0].Tone)
	}
}

func TestFramer_Update_Broadcast(t *testing.T) {
	// Broadcast relationship → neutral status update.
	f := framer.New()
	c := makeCommitment("c-014", "alex", commitment.CommitmentHard, nil)
	risk := commitment.RiskAssessment{Score: 45, Level: "at_risk"}
	td := makeTiming("today", "today_brief")
	nc := makeNC("broadcast", 0)

	nudges := f.Frame(ctx, c, risk, td, nc)

	if nudges[0].Tone != "update" {
		t.Errorf("expected tone=update for broadcast, got %q", nudges[0].Tone)
	}
	if !strings.Contains(nudges[0].Draft, "Team") {
		t.Errorf("expected broadcast draft to start with 'Team', got %q", nudges[0].Draft)
	}
}

func TestFramer_Channel_UsedFromNudgeContext(t *testing.T) {
	// Channel from NudgeContext should be reflected in the nudge.
	f := framer.New()
	c := makeCommitment("c-015", "alex", commitment.CommitmentHard, nil)
	risk := commitment.RiskAssessment{Score: 45, Level: "at_risk"}
	td := makeTiming("today", "today_brief")
	nc := commitment.NudgeContext{
		Sender:       "priya",
		Relationship: "peer",
		Channel:      "slack_channel",
		PriorNudges:  0,
	}

	nudges := f.Frame(ctx, c, risk, td, nc)

	if nudges[0].Channel != "slack_channel" {
		t.Errorf("expected Channel=slack_channel from NudgeContext, got %q", nudges[0].Channel)
	}
}
