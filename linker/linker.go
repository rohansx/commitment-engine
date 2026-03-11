// Package linker correlates a Commitment against a pool of Signals to produce
// a slice of Evidence with sentiment annotations.
package linker

import (
	"context"
	"strings"
	"time"

	commitment "github.com/rohansx/commitment-engine"
	"github.com/google/uuid"
)

const (
	// Minimum topic overlap to consider a signal as related evidence
	minTopicOverlap = 0.15
	// Minimum name similarity to consider as a matching author
	minNameSimilarity = 0.75
)

// Linker correlates commitments to supporting evidence signals.
type Linker interface {
	Link(ctx context.Context, c *commitment.Commitment, signals []commitment.Signal, known []commitment.Commitment) []commitment.Evidence
}

type linker struct{}

// New creates a Linker.
func New() Linker {
	return &linker{}
}

// Link scans signals for content related to the commitment and returns
// annotated Evidence items.
func (l *linker) Link(_ context.Context, c *commitment.Commitment, signals []commitment.Signal, known []commitment.Commitment) []commitment.Evidence {
	var evidence []commitment.Evidence

	for _, sig := range signals {
		overlap := topicOverlap(c.Statement, sig.Content)

		// The originating signal: exact match or very high topic overlap (>0.5).
		isOriginating := sig.Content == c.Statement || overlap >= 0.5

		if !isOriginating {
			// Non-originating signals must have meaningful topic relevance.
			// Author match alone is not enough — it would link every message
			// from the same person as evidence.
			if overlap < minTopicOverlap {
				continue
			}
		}

		sentiment := "supports"
		if !isOriginating {
			sentiment = classifySentiment(c, sig)
		}

		ev := commitment.Evidence{
			ID:           uuid.NewString(),
			CommitmentID: c.ID,
			SourceType:   sig.Source,
			SourceURL:    sig.URL,
			Snippet:      truncate(sig.Content, 200),
			Sentiment:    sentiment,
			Timestamp:    sig.Timestamp,
			IngestedAt:   time.Now(),
		}
		evidence = append(evidence, ev)
	}

	return evidence
}

// classifySentiment determines whether a signal supports, contradicts, or is
// neutral with respect to a commitment.
func classifySentiment(c *commitment.Commitment, sig commitment.Signal) string {
	content := strings.ToLower(sig.Content)

	// Contradiction markers
	contradiction := []string{
		"blocked", "can't", "cannot", "won't", "will not", "not ready",
		"not going to", "delayed", "postponed", "cancelled", "scrapped",
		"slipped", "pushed back", "overdue", "behind", "stuck",
	}
	for _, marker := range contradiction {
		if strings.Contains(content, marker) {
			return "contradicts"
		}
	}

	// Support markers
	progress := []string{
		"shipped", "deployed", "released", "completed", "done", "finished",
		"merged", "reviewed", "approved", "on track", "making progress",
		"almost done", "nearly", "ready", "good to go", "lgtm",
		"working on", "in progress", "opened pr", "submitted",
	}
	for _, marker := range progress {
		if strings.Contains(content, marker) {
			return "supports"
		}
	}

	// If the author matches and the content overlaps, lean supports
	if nameSimilarity(c.Owner, sig.Author) >= minNameSimilarity {
		return "supports"
	}

	return "neutral"
}

// truncate returns at most n runes of s.
func truncate(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n]) + "…"
}
