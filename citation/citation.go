// Package citation implements the Citation Compiler.
//
// Iron rule: if a claim cannot be cited from evidence, it is not made.
// Every output claim must resolve to at least one source evidence item.
package citation

import (
	"fmt"
	"log"
	"strings"
	"time"

	commitment "github.com/cosassistant/commitment-engine"
)

// Compiler compiles citations from claims and evidence.
type Compiler interface {
	Compile(claims []string, evidence []commitment.Evidence) []commitment.Citation
}

type compiler struct {
	logger *log.Logger
}

// New creates a CitationCompiler. Pass a non-nil logger to capture dropped
// claims; pass nil to use the default logger.
func New(logger *log.Logger) Compiler {
	if logger == nil {
		logger = log.Default()
	}
	return &compiler{logger: logger}
}

// Compile links each claim to the best matching evidence item.
// Claims that cannot be matched to evidence are dropped (iron rule) and
// logged for auditability.
func (c *compiler) Compile(claims []string, evidence []commitment.Evidence) []commitment.Citation {
	if len(evidence) == 0 {
		for _, claim := range claims {
			c.logger.Printf("citation: dropped claim (no evidence): %q", claim)
		}
		return []commitment.Citation{}
	}

	citations := make([]commitment.Citation, 0, len(claims))
	for _, claim := range claims {
		best := findBestEvidence(claim, evidence)
		if best == nil {
			c.logger.Printf("citation: dropped claim (no matching evidence): %q", claim)
			continue
		}
		citations = append(citations, commitment.Citation{
			Claim:      claim,
			SourceURL:  best.SourceURL,
			SourceType: best.SourceType,
			Label:      formatLabel(*best),
			Timestamp:  best.Timestamp,
		})
	}
	return citations
}

// findBestEvidence returns the evidence item with the highest textual overlap
// to the claim. Returns nil if no evidence meets the minimum threshold.
func findBestEvidence(claim string, evidence []commitment.Evidence) *commitment.Evidence {
	const minScore = 0.05 // Very lenient — any related evidence qualifies

	bestScore := 0.0
	var best *commitment.Evidence

	claimWords := wordSet(claim)

	for i, ev := range evidence {
		score := jaccardWords(claimWords, wordSet(ev.Snippet))
		// Also accept if the evidence URL or source type contains the claim keyword
		if score == 0 && containsAnyWord(claimWords, ev.SourceType) {
			score = minScore
		}
		if score > bestScore {
			bestScore = score
			ev := evidence[i] // capture loop variable
			best = &ev
		}
	}

	// If no textual match at all, return the most recent evidence as a fallback
	// This ensures every cited claim has at least a timestamp reference.
	if best == nil || bestScore < minScore {
		// Still require some minimal overlap for the iron rule to hold.
		// Return nil to indicate the claim should be dropped.
		return nil
	}

	return best
}

// wordSet splits s into a set of lowercase words.
func wordSet(s string) map[string]struct{} {
	words := strings.Fields(strings.ToLower(s))
	out := make(map[string]struct{}, len(words))
	for _, w := range words {
		w = strings.Trim(w, ".,!?;:\"'()")
		if len(w) > 2 {
			out[w] = struct{}{}
		}
	}
	return out
}

// jaccardWords computes Jaccard similarity between two word sets.
func jaccardWords(a, b map[string]struct{}) float64 {
	if len(a) == 0 && len(b) == 0 {
		return 1.0
	}
	intersection := 0
	for w := range a {
		if _, ok := b[w]; ok {
			intersection++
		}
	}
	union := len(a) + len(b) - intersection
	if union == 0 {
		return 0
	}
	return float64(intersection) / float64(union)
}

// containsAnyWord returns true if s contains any word from the set.
func containsAnyWord(words map[string]struct{}, s string) bool {
	sl := strings.ToLower(s)
	for w := range words {
		if strings.Contains(sl, w) {
			return true
		}
	}
	return false
}

// formatLabel builds a label like "slack, March 5" from an evidence item.
func formatLabel(ev commitment.Evidence) string {
	if ev.Timestamp.IsZero() {
		return ev.SourceType
	}
	return fmt.Sprintf("%s, %s", ev.SourceType, ev.Timestamp.Format("January 2, 2006"))
}

// FromEvidence builds a single citation directly from an evidence item.
// Used when a specific claim maps to a specific evidence.
func FromEvidence(claim string, ev commitment.Evidence) commitment.Citation {
	return commitment.Citation{
		Claim:      claim,
		SourceURL:  ev.SourceURL,
		SourceType: ev.SourceType,
		Label:      formatLabel(ev),
		Timestamp:  ev.Timestamp,
	}
}

// MostRecentTimestamp returns the most recent evidence timestamp, or zero.
func MostRecentTimestamp(evidence []commitment.Evidence) time.Time {
	var latest time.Time
	for _, ev := range evidence {
		if ev.Timestamp.After(latest) {
			latest = ev.Timestamp
		}
	}
	return latest
}
