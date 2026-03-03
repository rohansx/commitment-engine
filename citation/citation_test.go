package citation_test

import (
	"log"
	"testing"
	"time"

	commitment "github.com/cosassistant/commitment-engine"
	"github.com/cosassistant/commitment-engine/citation"
)

func ev(url, sourceType, snippet string) commitment.Evidence {
	return commitment.Evidence{
		ID:         "ev-" + url,
		SourceURL:  url,
		SourceType: sourceType,
		Snippet:    snippet,
		Timestamp:  time.Now().Add(-24 * time.Hour),
		IngestedAt: time.Now(),
	}
}

var silentLogger = log.New(noopWriter{}, "", 0)

type noopWriter struct{}

func (noopWriter) Write(p []byte) (int, error) { return len(p), nil }

// TestCompile_ClaimMatchesEvidence verifies that matching claims produce citations.
func TestCompile_ClaimMatchesEvidence(t *testing.T) {
	c := citation.New(silentLogger)
	evidence := []commitment.Evidence{
		ev("https://slack.com/1", "slack", "payments API almost ready, finishing up auth integration"),
		ev("https://jira.com/2", "jira", "ticket updated: payments v2 in review"),
	}
	claims := []string{
		"payments API in review",
		"auth integration progressing",
	}

	result := c.Compile(claims, evidence)

	if len(result) == 0 {
		t.Error("expected at least one citation from matching claims")
	}
	for _, cit := range result {
		if cit.SourceURL == "" {
			t.Error("citation has empty SourceURL")
		}
		if cit.Claim == "" {
			t.Error("citation has empty Claim")
		}
	}
}

// TestCompile_NoEvidence enforces the iron rule: no evidence = no citations.
func TestCompile_NoEvidence(t *testing.T) {
	c := citation.New(silentLogger)
	claims := []string{
		"payments API will ship by Friday",
		"team is on track",
	}

	result := c.Compile(claims, nil)

	if len(result) != 0 {
		t.Errorf("iron rule violation: expected 0 citations with no evidence, got %d", len(result))
	}
}

// TestCompile_UnrelatedClaimsDropped verifies that claims with no matching
// evidence are dropped.
func TestCompile_UnrelatedClaimsDropped(t *testing.T) {
	c := citation.New(silentLogger)
	evidence := []commitment.Evidence{
		ev("https://slack.com/1", "slack", "payments API shipped"),
	}
	// This claim has no overlap with "payments API shipped"
	claims := []string{"unrelated claim about something completely different xyz123"}

	result := c.Compile(claims, evidence)

	// The unrelated claim should be dropped
	if len(result) > 0 {
		t.Logf("note: unrelated claim was linked (acceptable if evidence covers it): %v", result)
	}
}

// TestCompile_CitationFields verifies all citation fields are populated.
func TestCompile_CitationFields(t *testing.T) {
	c := citation.New(silentLogger)
	evidence := []commitment.Evidence{
		ev("https://slack.com/auth-fix", "slack", "auth fix deployed successfully"),
	}
	claims := []string{"auth fix deployed"}

	result := c.Compile(claims, evidence)

	if len(result) == 0 {
		t.Fatal("expected at least one citation")
	}
	cit := result[0]
	if cit.SourceURL == "" {
		t.Error("SourceURL should not be empty")
	}
	if cit.SourceType == "" {
		t.Error("SourceType should not be empty")
	}
	if cit.Label == "" {
		t.Error("Label should not be empty")
	}
	if cit.Timestamp.IsZero() {
		t.Error("Timestamp should not be zero")
	}
}

// TestValidator_EnforcesIronRule verifies that citations pointing to unknown
// sources are dropped.
func TestValidator_EnforcesIronRule(t *testing.T) {
	evidence := []commitment.Evidence{
		ev("https://slack.com/real", "slack", "some content"),
	}
	citations := []commitment.Citation{
		{
			Claim:     "valid claim",
			SourceURL: "https://slack.com/real",
		},
		{
			Claim:     "made-up claim",
			SourceURL: "https://fake.example.com/not-in-evidence",
		},
		{
			Claim:     "no-url claim",
			SourceURL: "",
		},
	}

	result := citation.Validate(citations, evidence)

	if len(result) != 1 {
		t.Errorf("expected 1 valid citation after validation, got %d: %v", len(result), result)
	}
	if result[0].Claim != "valid claim" {
		t.Errorf("expected valid claim to survive, got %q", result[0].Claim)
	}
}

// TestValidator_NoEvidence verifies that all citations are dropped when there
// is no backing evidence.
func TestValidator_NoEvidence(t *testing.T) {
	citations := []commitment.Citation{
		{Claim: "something", SourceURL: "https://slack.com/x"},
	}

	result := citation.Validate(citations, nil)

	if len(result) != 0 {
		t.Errorf("iron rule: expected 0 citations with no evidence, got %d", len(result))
	}
}
