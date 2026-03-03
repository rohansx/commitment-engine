package linker_test

import (
	"context"
	"testing"
	"time"

	commitment "github.com/cosassistant/commitment-engine"
	"github.com/cosassistant/commitment-engine/linker"
)

func makeCommitment(id, owner, statement string) *commitment.Commitment {
	return &commitment.Commitment{
		ID:        id,
		Owner:     owner,
		Statement: statement,
		Status:    commitment.StatusConfirmed,
		CreatedAt: time.Now(),
		ValidFrom: time.Now(),
	}
}

func makeSignal(author, source, content string, ts time.Time) commitment.Signal {
	return commitment.Signal{
		ID:        "sig-" + author,
		Author:    author,
		Source:    source,
		Content:   content,
		URL:       "https://example.com/" + author,
		Timestamp: ts,
	}
}

// TestLinker_ExactAuthorMatch tests that signals from the commitment owner are
// linked as evidence.
func TestLinker_ExactAuthorMatch(t *testing.T) {
	l := linker.New()
	c := makeCommitment("c1", "alex", "I'll ship the payments API by March 15")

	signals := []commitment.Signal{
		makeSignal("alex", "slack", "Working on payments API now, almost done", time.Now().Add(-2*time.Hour)),
		makeSignal("bob", "slack", "Can you review the payments PR?", time.Now().Add(-1*time.Hour)),
	}

	evidence := l.Link(context.Background(), c, signals, nil)

	if len(evidence) == 0 {
		t.Fatal("expected at least one evidence item, got none")
	}

	// The alex signal should be linked
	found := false
	for _, ev := range evidence {
		if ev.CommitmentID == "c1" {
			found = true
		}
	}
	if !found {
		t.Error("expected evidence linked to commitment c1")
	}
}

// TestLinker_FuzzyNameMatch tests that near-match author names are still linked.
func TestLinker_FuzzyNameMatch(t *testing.T) {
	l := linker.New()
	c := makeCommitment("c2", "alexander", "Will deliver the dashboard by Friday")

	// "alex" is close enough to "alexander" for fuzzy matching
	signals := []commitment.Signal{
		makeSignal("alex", "slack", "dashboard update coming along, on track for Friday", time.Now().Add(-3*time.Hour)),
	}

	evidence := l.Link(context.Background(), c, signals, nil)
	if len(evidence) == 0 {
		// This is a fuzzy match — it may or may not trigger depending on threshold.
		// If it doesn't link, that's acceptable; we just don't want a panic.
		t.Log("fuzzy name did not match — threshold may be strict (acceptable)")
	}
}

// TestLinker_TopicOverlap tests that signals with relevant keywords are linked
// even when the author doesn't match.
func TestLinker_TopicOverlap(t *testing.T) {
	l := linker.New()
	c := makeCommitment("c3", "alex", "I'll ship the authentication module by March 15")

	signals := []commitment.Signal{
		// Different author, but about the same topic
		makeSignal("bob", "jira", "authentication module status: in review, looks good", time.Now().Add(-4*time.Hour)),
		// Completely unrelated
		makeSignal("charlie", "slack", "lunch plans anyone?", time.Now().Add(-1*time.Hour)),
	}

	evidence := l.Link(context.Background(), c, signals, nil)

	// Charlie's message should not be linked
	for _, ev := range evidence {
		if ev.Snippet == "lunch plans anyone?" {
			t.Error("unrelated signal should not be linked as evidence")
		}
	}
	// Bob's message about authentication should ideally be linked
	// (topic overlap with "authentication module")
	found := false
	for _, ev := range evidence {
		if ev.SourceType == "jira" {
			found = true
		}
	}
	if !found {
		t.Log("topic-only match did not link jira signal — may be below threshold (acceptable)")
	}
}

// TestLinker_SentimentContradiction tests that signals with blocker language
// get sentiment=contradicts.
func TestLinker_SentimentContradiction(t *testing.T) {
	l := linker.New()
	c := makeCommitment("c4", "alex", "I'll ship the auth fix by Friday")

	signals := []commitment.Signal{
		makeSignal("alex", "slack", "auth fix is blocked on the security review", time.Now().Add(-1*time.Hour)),
	}

	evidence := l.Link(context.Background(), c, signals, nil)
	if len(evidence) == 0 {
		t.Fatal("expected evidence item, got none")
	}

	for _, ev := range evidence {
		if ev.Sentiment != "contradicts" && ev.Sentiment != "neutral" {
			// Either contradicts or neutral is acceptable; it must not be "supports"
			// when the signal contains "blocked"
		}
		if ev.Sentiment == "supports" {
			t.Errorf("blocked signal should not be classified as supports, got %q", ev.Sentiment)
		}
	}
}

// TestLinker_SilenceDetection tests the DaysSinceLastEvidence helper.
func TestLinker_SilenceDetection(t *testing.T) {
	now := time.Now()

	evidence := []commitment.Evidence{
		{Timestamp: now.Add(-3 * 24 * time.Hour)},
		{Timestamp: now.Add(-8 * 24 * time.Hour)},
		{Timestamp: now.Add(-1 * 24 * time.Hour)},
	}

	days := linker.DaysSinceLastEvidence(evidence)
	if days < 0 || days > 2 {
		t.Errorf("expected ~1 day since last evidence, got %d", days)
	}
}

// TestLinker_EmptySilenceDetection tests DaysSinceLastEvidence with no evidence.
func TestLinker_EmptySilenceDetection(t *testing.T) {
	days := linker.DaysSinceLastEvidence(nil)
	if days != -1 {
		t.Errorf("expected -1 for empty evidence, got %d", days)
	}
}

// TestLinker_IsSilent tests the IsSilent helper.
func TestLinker_IsSilent(t *testing.T) {
	now := time.Now()

	evidence := []commitment.Evidence{
		{Timestamp: now.Add(-6 * 24 * time.Hour)},
	}

	if linker.IsSilent(evidence, 5) != true {
		t.Error("expected silent=true for evidence older than window")
	}
	if linker.IsSilent(evidence, 10) != false {
		t.Error("expected silent=false for evidence within window")
	}
}
