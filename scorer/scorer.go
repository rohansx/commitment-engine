// Package scorer computes multi-dimensional risk scores for commitments.
// Scores are 0-100, transparent, and fully auditable — every point maps to a
// named factor. See docs/risk-scoring.md for the full design rationale.
package scorer

import (
	"math"
	"time"

	commitment "github.com/rohansx/commitment-engine"
)

// Scorer computes a RiskAssessment for a commitment given its evidence.
type Scorer interface {
	Score(c *commitment.Commitment, evidence []commitment.Evidence, known []commitment.Commitment) commitment.RiskAssessment
}

// HistoryScorer extends Scorer with pattern scoring via owner history.
type HistoryScorer interface {
	Scorer
	ScoreWithOwnerHistory(c *commitment.Commitment, evidence []commitment.Evidence, known []commitment.Commitment, ownerHistory []commitment.Commitment) commitment.RiskAssessment
}

// NewHistoryScorer creates a HistoryScorer with the given config.
func NewHistoryScorer(cfg Config) HistoryScorer {
	if cfg.Staleness.WarnDays == 0 {
		cfg.Staleness.WarnDays = 5
	}
	if cfg.Staleness.CriticalDays == 0 {
		cfg.Staleness.CriticalDays = 10
	}
	return &scorer{cfg: cfg}
}

// Config configures scorer thresholds.
type Config struct {
	Staleness StalenessConfig
}

// DefaultConfig returns safe production defaults.
func DefaultConfig() Config {
	return Config{
		Staleness: StalenessConfig{
			WarnDays:     5,
			CriticalDays: 10,
		},
	}
}

type scorer struct {
	cfg Config
}

// New creates a Scorer with the given config.
func New(cfg Config) Scorer {
	if cfg.Staleness.WarnDays == 0 {
		cfg.Staleness.WarnDays = 5
	}
	if cfg.Staleness.CriticalDays == 0 {
		cfg.Staleness.CriticalDays = 10
	}
	return &scorer{cfg: cfg}
}

// Score computes a risk assessment for c given evidence and the pool of all
// known commitments (needed for dependency and cascading dimensions).
func (s *scorer) Score(c *commitment.Commitment, evidence []commitment.Evidence, known []commitment.Commitment) commitment.RiskAssessment {
	var (
		total   float64
		factors []string
	)

	add := func(d dimensionResult) {
		if d.points > 0 {
			total += d.points
			if d.factor != "" {
				factors = append(factors, d.factor)
			}
		}
	}

	add(temporal(c))
	add(staleness(evidence, s.cfg.Staleness))
	add(compound(c, evidence))
	add(dependency(c, known))
	add(pattern(c)) // always 0 in v0.1.0
	add(conflict(evidence))
	add(cascading(c, known))

	score := int(math.Min(total, 100))

	level := scoreLevel(score)

	return commitment.RiskAssessment{
		Score:        score,
		Level:        level,
		Factors:      factors,
		Explanation:  buildExplanation(level, factors),
		Citations:    buildCitations(evidence),
		CalculatedAt: time.Now(),
	}
}

// ScoreWithOwnerHistory is like Score but also incorporates owner's historical
// commitment outcomes to compute the pattern dimension.
func (s *scorer) ScoreWithOwnerHistory(c *commitment.Commitment, evidence []commitment.Evidence, known []commitment.Commitment, ownerHistory []commitment.Commitment) commitment.RiskAssessment {
	var (
		total   float64
		factors []string
	)

	add := func(d dimensionResult) {
		if d.points > 0 {
			total += d.points
			if d.factor != "" {
				factors = append(factors, d.factor)
			}
		}
	}

	add(temporal(c))
	add(staleness(evidence, s.cfg.Staleness))
	add(compound(c, evidence))
	add(dependency(c, known))
	add(patternFromHistory(c.Owner, ownerHistory))
	add(conflict(evidence))
	add(cascading(c, known))

	score := int(math.Min(total, 100))
	level := scoreLevel(score)

	return commitment.RiskAssessment{
		Score:        score,
		Level:        level,
		Factors:      factors,
		Explanation:  buildExplanation(level, factors),
		Citations:    buildCitations(evidence),
		CalculatedAt: time.Now(),
	}
}

// scoreLevel maps a numeric score to a human-readable level.
func scoreLevel(score int) string {
	switch {
	case score >= 80:
		return "critical"
	case score >= 65:
		return "overdue"
	case score >= 40:
		return "at_risk"
	default:
		return "on_track"
	}
}

// buildCitations converts evidence to citations for the risk assessment.
func buildCitations(evidence []commitment.Evidence) []commitment.Citation {
	if len(evidence) == 0 {
		return []commitment.Citation{}
	}
	citations := make([]commitment.Citation, 0, len(evidence))
	for _, ev := range evidence {
		if ev.SourceURL == "" {
			continue
		}
		citations = append(citations, commitment.Citation{
			Claim:      ev.Snippet,
			SourceURL:  ev.SourceURL,
			SourceType: ev.SourceType,
			Label:      formatLabel(ev),
			Timestamp:  ev.Timestamp,
		})
	}
	return citations
}

// formatLabel builds a human-readable label like "Slack, #eng, March 5".
func formatLabel(ev commitment.Evidence) string {
	if ev.Timestamp.IsZero() {
		return ev.SourceType
	}
	return ev.SourceType + ", " + ev.Timestamp.Format("January 2")
}
