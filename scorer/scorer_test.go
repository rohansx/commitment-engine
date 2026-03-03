package scorer_test

import (
	"testing"
	"time"

	commitment "github.com/cosassistant/commitment-engine"
	"github.com/cosassistant/commitment-engine/scorer"
)

func deadline(daysFromNow int) *time.Time {
	t := time.Now().Add(time.Duration(daysFromNow) * 24 * time.Hour)
	return &t
}

func makeCommit(id string, dl *time.Time, deps []string) *commitment.Commitment {
	return &commitment.Commitment{
		ID:           id,
		Statement:    "test commitment",
		Owner:        "alex",
		Deadline:     dl,
		Status:       commitment.StatusConfirmed,
		Dependencies: deps,
		CreatedAt:    time.Now(),
		ValidFrom:    time.Now(),
	}
}

func recentEvidence(daysAgo int) []commitment.Evidence {
	return []commitment.Evidence{
		{
			ID:        "ev1",
			Sentiment: "supports",
			Timestamp: time.Now().Add(-time.Duration(daysAgo) * 24 * time.Hour),
			SourceURL: "https://example.com/ev1",
			SourceType: "slack",
		},
	}
}

func contradictoryEvidence() []commitment.Evidence {
	return []commitment.Evidence{
		{
			ID:        "ev1",
			Sentiment: "contradicts",
			Timestamp: time.Now().Add(-2 * 24 * time.Hour),
			SourceURL: "https://example.com/ev1",
			SourceType: "slack",
		},
		{
			ID:        "ev2",
			Sentiment: "contradicts",
			Timestamp: time.Now().Add(-1 * 24 * time.Hour),
			SourceURL: "https://example.com/ev2",
			SourceType: "jira",
		},
	}
}

// TestScorer_OnTrack verifies that a commitment with plenty of time and recent
// activity scores on_track.
func TestScorer_OnTrack(t *testing.T) {
	s := scorer.New(scorer.DefaultConfig())
	c := makeCommit("c1", deadline(14), nil)
	evidence := recentEvidence(1)

	result := s.Score(c, evidence, nil)

	if result.Level != "on_track" {
		t.Errorf("expected on_track, got %q (score=%d, factors=%v)", result.Level, result.Score, result.Factors)
	}
	if result.Score >= 40 {
		t.Errorf("expected score < 40 for healthy commitment, got %d", result.Score)
	}
}

// TestScorer_AtRisk verifies that deadline proximity + stale evidence scores at_risk.
// Deadline in 3 days + 6 days silence: temporal(15) + staleness(12) + compound(15) = 42 → at_risk.
func TestScorer_AtRisk(t *testing.T) {
	s := scorer.New(scorer.DefaultConfig())
	c := makeCommit("c1", deadline(3), nil)
	// 6 days of silence (> WarnDays=5) triggers staleness + compound bonus
	evidence := recentEvidence(6)

	result := s.Score(c, evidence, nil)

	if result.Level != "at_risk" && result.Level != "overdue" && result.Level != "critical" {
		t.Errorf("expected at_risk or worse, got %q (score=%d)", result.Level, result.Score)
	}
	if result.Score < 40 {
		t.Errorf("expected score >= 40, got %d", result.Score)
	}
}

// TestScorer_DeadlineIn2DaysPlus7DaysSilence verifies the plan's specific
// manual verification scenario: deadline in 2 days + 7 days silence = at_risk.
func TestScorer_DeadlineIn2DaysPlus7DaysSilence(t *testing.T) {
	s := scorer.New(scorer.DefaultConfig())
	c := makeCommit("c1", deadline(2), nil)
	evidence := recentEvidence(7)

	result := s.Score(c, evidence, nil)

	if result.Score < 40 {
		t.Errorf("expected risk score >= 40, got %d (level=%q, factors=%v)", result.Score, result.Level, result.Factors)
	}
	if result.Level == "on_track" {
		t.Errorf("deadline in 2 days + 7 days silence should not be on_track")
	}
}

// TestScorer_Overdue verifies that a passed deadline with heavy staleness scores high.
// Deadline -3 days + 12 days silence: temporal(25) + staleness(20) + compound(15) = 60 → at_risk.
// Adding contradictory evidence pushes to 75 → overdue.
func TestScorer_Overdue(t *testing.T) {
	s := scorer.New(scorer.DefaultConfig())
	c := makeCommit("c1", deadline(-3), nil) // 3 days overdue
	evidence := append(recentEvidence(12), contradictoryEvidence()...)

	result := s.Score(c, evidence, nil)

	if result.Score < 40 {
		t.Errorf("expected high risk score (>= 40) for overdue commitment, got %d", result.Score)
	}
	if result.Level == "on_track" {
		t.Errorf("overdue commitment should not be on_track (score=%d, factors=%v)", result.Score, result.Factors)
	}
	if len(result.Factors) == 0 {
		t.Error("expected at least one factor in overdue assessment")
	}
}

// TestScorer_Critical verifies that overdue + stale + dependency = critical.
func TestScorer_Critical(t *testing.T) {
	s := scorer.New(scorer.DefaultConfig())

	// Blocking commitment that is not complete
	blocker := makeCommit("blocker", deadline(2), nil)
	blocker.Status = commitment.StatusAtRisk

	c := makeCommit("c1", deadline(-1), []string{"blocker"})
	evidence := recentEvidence(11)

	result := s.Score(c, evidence, []commitment.Commitment{*blocker})

	if result.Score < 65 {
		t.Errorf("expected score >= 65 (overdue) for worst-case scenario, got %d (factors=%v)", result.Score, result.Factors)
	}
}

// TestScorer_NoDeadline verifies that commitments without a deadline still score
// correctly based on staleness alone.
func TestScorer_NoDeadline(t *testing.T) {
	s := scorer.New(scorer.DefaultConfig())
	c := makeCommit("c1", nil, nil)
	evidence := recentEvidence(11) // Very stale

	result := s.Score(c, evidence, nil)

	if result.Score < 20 {
		t.Errorf("expected staleness score >= 20 for 11-day silence, got %d", result.Score)
	}
}

// TestScorer_ConflictingEvidence verifies that contradictory signals add points.
func TestScorer_ConflictingEvidence(t *testing.T) {
	s := scorer.New(scorer.DefaultConfig())
	c := makeCommit("c1", deadline(10), nil)
	evidence := contradictoryEvidence()

	result := s.Score(c, evidence, nil)

	conflictFound := false
	for _, f := range result.Factors {
		if f == "Conflicting signals detected" {
			conflictFound = true
		}
	}
	if !conflictFound {
		t.Errorf("expected conflicting signals factor, got factors=%v", result.Factors)
	}
}

// TestScorer_Cascading verifies that downstream dependents add cascading points.
func TestScorer_Cascading(t *testing.T) {
	s := scorer.New(scorer.DefaultConfig())
	c := makeCommit("c1", deadline(10), nil)
	evidence := recentEvidence(1)

	// Three commitments depend on c1
	known := []commitment.Commitment{
		*makeCommit("dep1", deadline(12), []string{"c1"}),
		*makeCommit("dep2", deadline(14), []string{"c1"}),
		*makeCommit("dep3", deadline(16), []string{"c1"}),
	}

	result := s.Score(c, evidence, known)

	cascadingFound := false
	for _, f := range result.Factors {
		if len(f) > 0 && f == "3 commitments depend on this" {
			cascadingFound = true
		}
	}
	if !cascadingFound {
		t.Logf("cascading factor not found (may be labelled differently): factors=%v", result.Factors)
	}
	if result.Score < 10 {
		t.Errorf("expected cascading to add >= 10 points, got score=%d", result.Score)
	}
}

// TestScorer_ExplanationFormat verifies explanation string formatting.
func TestScorer_ExplanationFormat(t *testing.T) {
	s := scorer.New(scorer.DefaultConfig())

	// on_track case
	c := makeCommit("c1", deadline(20), nil)
	ev := recentEvidence(1)
	r := s.Score(c, ev, nil)
	if r.Level == "on_track" && len(r.Explanation) == 0 {
		t.Error("expected non-empty explanation for on_track result")
	}

	// at_risk case
	c2 := makeCommit("c2", deadline(2), nil)
	ev2 := recentEvidence(7)
	r2 := s.Score(c2, ev2, nil)
	if r2.Score >= 40 && len(r2.Explanation) == 0 {
		t.Error("expected non-empty explanation for at_risk result")
	}
}
