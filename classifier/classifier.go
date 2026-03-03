// Package classifier detects and classifies commitments in signal content.
// It uses a hybrid approach: fast rule-based analysis first, followed by an
// optional LLM call for ambiguous signals.
package classifier

import (
	"context"
	"fmt"
	"time"

	"github.com/cosassistant/commitment-engine/llm"
	"github.com/google/uuid"

	commitment "github.com/cosassistant/commitment-engine"
)

// Config configures the classifier.
type Config struct {
	// Provider is the LLM backend. Required.
	Provider llm.Provider

	// ConfidenceThreshold is the minimum confidence for a commitment to be
	// emitted as a full Commitment (vs. routed to review queue).
	// Default: 0.75
	ConfidenceThreshold float64

	// VerificationBandLow is the lower bound of the mid-confidence band that
	// triggers a second LLM verification pass.
	// Default: 0.70
	VerificationBandLow float64

	// VerificationBandHigh is the upper bound. Above this, verification is skipped.
	// Default: 0.90
	VerificationBandHigh float64
}

func (c *Config) setDefaults() {
	if c.ConfidenceThreshold == 0 {
		c.ConfidenceThreshold = 0.75
	}
	if c.VerificationBandLow == 0 {
		c.VerificationBandLow = 0.70
	}
	if c.VerificationBandHigh == 0 {
		c.VerificationBandHigh = 0.90
	}
}

// Classifier detects commitments in signals.
type Classifier interface {
	Classify(ctx context.Context, sig commitment.Signal) (*commitment.Commitment, error)
}

// hybridClassifier is the default implementation.
type hybridClassifier struct {
	config   Config
	verifier *verifier
}

// New creates a Classifier with the given config.
func New(cfg Config) Classifier {
	cfg.setDefaults()
	return &hybridClassifier{
		config:   cfg,
		verifier: &verifier{provider: cfg.Provider},
	}
}

// Classify analyses a signal and returns a Commitment or an error.
// A non-nil Commitment is always returned (even for non-commitments); the
// caller should inspect Commitment.Status to know if it landed in the review
// queue.
func (c *hybridClassifier) Classify(ctx context.Context, sig commitment.Signal) (*commitment.Commitment, error) {
	// --- Rule pass ---
	rule := Analyze(sig.Content)

	// High-confidence rule rejection — skip LLM entirely
	if rule.Confidence >= 0.88 && rule.Score == 0 && !rule.NeedsLLM {
		return c.buildRejection(sig, rule), nil
	}

	// High-confidence rule acceptance — skip LLM
	if rule.Confidence >= 0.92 && rule.Score >= 0.85 && !rule.NeedsLLM {
		return c.buildFromRules(sig, rule), nil
	}

	// --- LLM pass ---
	userMsg := BuildUserMessage(sig.Author, sig.Source, sig.Channel, sig.Content)
	result, err := c.config.Provider.Classify(ctx, SystemPrompt, userMsg)
	if err != nil {
		return nil, fmt.Errorf("classifier: LLM call failed for signal %s: %w", sig.ID, err)
	}

	// --- Verification pass for mid-confidence ---
	if result.Confidence >= c.config.VerificationBandLow && result.Confidence < c.config.VerificationBandHigh {
		result = c.verifier.verify(ctx, sig.Content, result)
	}

	// --- Merge rule + LLM confidence ---
	finalConf := mergeConfidence(rule.Confidence, result.Confidence, false)
	result.Confidence = finalConf

	// --- Route to review queue if still below threshold ---
	if result.Confidence < c.config.ConfidenceThreshold || !result.IsCommitment {
		return c.buildFromLLM(sig, result, true), nil
	}

	return c.buildFromLLM(sig, result, false), nil
}

// buildRejection creates a non-commitment result from rules only.
func (c *hybridClassifier) buildRejection(sig commitment.Signal, rule RuleResult) *commitment.Commitment {
	reason := "rule-based rejection"
	switch {
	case rule.IsQuestion:
		reason = "question or directive, not a commitment"
	case rule.IsPastTense:
		reason = "past tense description of completed action"
	case rule.IsNegation:
		reason = "explicit negation of commitment"
	case rule.IsSarcasm:
		reason = "sarcasm detected"
	case rule.IsVague:
		reason = "vague aspiration without a concrete deadline"
	}
	now := time.Now()
	return &commitment.Commitment{
		ID:         uuid.NewString(),
		Statement:  sig.Content,
		Owner:      sig.Author,
		Confidence: rule.Confidence,
		Type:       commitment.CommitmentType("none"),
		Status:     commitment.StatusDetected,
		Reasoning:  reason,
		Evidence:   []commitment.Evidence{},
		Citations:  []commitment.Citation{},
		CreatedAt:  now,
		ValidFrom:  now,
	}
}

// buildFromRules creates a Commitment purely from rule analysis.
func (c *hybridClassifier) buildFromRules(sig commitment.Signal, rule RuleResult) *commitment.Commitment {
	now := time.Now()
	return &commitment.Commitment{
		ID:         uuid.NewString(),
		Statement:  sig.Content,
		Owner:      sig.Author,
		Confidence: rule.Confidence,
		Type:       commitment.CommitmentHard,
		Status:     commitment.StatusDetected,
		Reasoning:  "rule-based detection: strong commitment signal with date",
		Evidence:   []commitment.Evidence{},
		Citations:  []commitment.Citation{},
		CreatedAt:  now,
		ValidFrom:  now,
	}
}

// buildFromLLM creates a Commitment from an LLM ClassificationResult.
// inReview=true routes to the review queue.
func (c *hybridClassifier) buildFromLLM(sig commitment.Signal, result llm.ClassificationResult, inReview bool) *commitment.Commitment {
	now := time.Now()

	ctype := mapType(result.Type)
	status := commitment.StatusDetected
	if inReview {
		// Use StatusDetected with low confidence — the engine will route to ReviewQueue
		status = commitment.StatusDetected
	}

	comm := &commitment.Commitment{
		ID:         uuid.NewString(),
		Statement:  result.Statement,
		Owner:      coalesce(result.Owner, sig.Author),
		Confidence: result.Confidence,
		Type:       ctype,
		Status:     status,
		Reasoning:  result.Reasoning,
		Evidence:   []commitment.Evidence{},
		Citations:  []commitment.Citation{},
		CreatedAt:  now,
		ValidFrom:  now,
	}

	if result.Statement == "" {
		comm.Statement = sig.Content
	}

	if result.Deadline != "" {
		if t, err := parseDate(result.Deadline); err == nil {
			comm.Deadline = &t
		}
	}

	return comm
}

// mapType converts a string type from the LLM to CommitmentType.
func mapType(t string) commitment.CommitmentType {
	switch t {
	case "hard":
		return commitment.CommitmentHard
	case "soft":
		return commitment.CommitmentSoft
	case "dependency":
		return commitment.CommitmentDependency
	case "deadline_change":
		return commitment.CommitmentDeadlineChange
	default:
		return commitment.CommitmentType("none")
	}
}

// parseDate attempts to parse a date string in common formats.
func parseDate(s string) (time.Time, error) {
	formats := []string{
		"2006-01-02",
		"2006-01-02T15:04:05Z",
		"2006-01-02T15:04:05-07:00",
		"January 2, 2006",
		"Jan 2, 2006",
		"Jan 2 2006",
	}
	for _, f := range formats {
		if t, err := time.Parse(f, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("could not parse date: %q", s)
}

// coalesce returns the first non-empty string.
func coalesce(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
