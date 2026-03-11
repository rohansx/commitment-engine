package scorer

import (
	"fmt"
	"math"
	"time"

	commitment "github.com/rohansx/commitment-engine"
	"github.com/rohansx/commitment-engine/linker"
)

// dimensionResult holds the output of a single scoring dimension.
type dimensionResult struct {
	points float64
	factor string // non-empty human-readable description, or "" for no contribution
}

// temporal scores deadline proximity.
//
//	Overdue:       25 points
//	≤3 days:       15 points
//	≤7 days:        8 points
//	>7 days:        0 points
func temporal(c *commitment.Commitment) dimensionResult {
	if c.Deadline == nil {
		return dimensionResult{}
	}
	days := daysUntil(*c.Deadline)
	switch {
	case days < 0:
		return dimensionResult{25, fmt.Sprintf("Overdue by %d days", -days)}
	case days <= 3:
		return dimensionResult{15, fmt.Sprintf("%d days to deadline", days)}
	case days <= 7:
		return dimensionResult{8, fmt.Sprintf("Deadline in %d days", days)}
	default:
		return dimensionResult{}
	}
}

// staleness scores how long ago the last evidence of activity was seen.
//
//	>10 days since last activity:  20 points
//	6-10 days:                     12 points
//	3-5 days:                       5 points
//	<3 days:                        0 points
func staleness(evidence []commitment.Evidence, cfg StalenessConfig) dimensionResult {
	daysSilent := linker.DaysSinceLastEvidence(evidence)
	if daysSilent < 0 {
		// No evidence at all — treat as fully stale
		return dimensionResult{20, "No activity recorded"}
	}
	switch {
	case daysSilent > cfg.CriticalDays:
		return dimensionResult{20, fmt.Sprintf("No activity in %d days", daysSilent)}
	case daysSilent > cfg.WarnDays:
		return dimensionResult{12, fmt.Sprintf("Last update %d days ago", daysSilent)}
	case daysSilent > 3:
		return dimensionResult{5, "Limited activity recently"}
	default:
		return dimensionResult{}
	}
}

// compound adds bonus points when both deadline is imminent AND activity is stale.
// This captures the qualitatively worse risk of an imminent deadline with no progress.
func compound(c *commitment.Commitment, evidence []commitment.Evidence) dimensionResult {
	if c.Deadline == nil {
		return dimensionResult{}
	}
	days := daysUntil(*c.Deadline)
	daysSilent := linker.DaysSinceLastEvidence(evidence)

	if days <= 3 && daysSilent > 5 {
		return dimensionResult{15, "Deadline imminent with no recent activity"}
	}
	return dimensionResult{}
}

// dependency scores unresolved blocking dependencies.
// Each unresolved dep adds 10 points.
func dependency(c *commitment.Commitment, known []commitment.Commitment) dimensionResult {
	if len(c.Dependencies) == 0 {
		return dimensionResult{}
	}
	unresolved := 0
	for _, depID := range c.Dependencies {
		for _, k := range known {
			if k.ID == depID {
				if k.Status != commitment.StatusCompleted && k.Status != commitment.StatusCancelled {
					unresolved++
				}
				break
			}
		}
	}
	if unresolved == 0 {
		return dimensionResult{}
	}
	return dimensionResult{
		points: float64(unresolved) * 10,
		factor: fmt.Sprintf("%d unresolved %s", unresolved, plural("dependency", "dependencies", unresolved)),
	}
}

// pattern scores owner reliability from historical commitment outcomes.
// Looks at completed vs missed commitments for the same owner.
//
//	< 40% completion rate: 20 points
//	< 60% completion rate: 10 points
//	≥ 60% completion rate:  0 points
func pattern(_ *commitment.Commitment) dimensionResult {
	return dimensionResult{} // no history available — use patternFromHistory when history is passed
}

// patternFromHistory computes a reliability score given the owner's past commitments.
// Only commitments with status completed or cancelled (missed) are considered.
func patternFromHistory(owner string, history []commitment.Commitment) dimensionResult {
	if len(history) == 0 {
		return dimensionResult{}
	}

	completed, missed := 0, 0
	for _, c := range history {
		if c.Owner != owner {
			continue
		}
		switch c.Status {
		case commitment.StatusCompleted:
			completed++
		case commitment.StatusCancelled:
			missed++
		}
	}

	total := completed + missed
	if total < 3 {
		// Not enough history to judge reliably.
		return dimensionResult{}
	}

	rate := float64(completed) / float64(total)
	switch {
	case rate < 0.40:
		return dimensionResult{20, fmt.Sprintf("Owner has low completion rate (%.0f%% of %d commitments)", rate*100, total)}
	case rate < 0.60:
		return dimensionResult{10, fmt.Sprintf("Owner completion rate below average (%.0f%%)", rate*100)}
	default:
		return dimensionResult{}
	}
}

// conflict scores contradictory evidence signals.
func conflict(evidence []commitment.Evidence) dimensionResult {
	contradictions := 0
	for _, ev := range evidence {
		if ev.Sentiment == "contradicts" {
			contradictions++
		}
	}
	if contradictions >= 2 {
		return dimensionResult{15, "Conflicting signals detected"}
	}
	if contradictions == 1 {
		return dimensionResult{5, "Signals are inconsistent"}
	}
	return dimensionResult{}
}

// cascading scores downstream impact — how many other commitments depend on
// this one.
func cascading(c *commitment.Commitment, known []commitment.Commitment) dimensionResult {
	dependents := 0
	for _, k := range known {
		for _, depID := range k.Dependencies {
			if depID == c.ID {
				dependents++
				break
			}
		}
	}
	switch {
	case dependents >= 3:
		return dimensionResult{10, fmt.Sprintf("%d commitments depend on this", dependents)}
	case dependents == 2:
		return dimensionResult{8, "2 commitments depend on this"}
	case dependents == 1:
		return dimensionResult{5, "1 commitment depends on this"}
	default:
		return dimensionResult{}
	}
}

// --- Helpers ---

// daysUntil returns positive int for future deadlines, negative for past.
func daysUntil(t time.Time) int {
	return int(math.Round(time.Until(t).Hours() / 24))
}

// plural returns singular when count==1, else plural.
func plural(singular, pluralForm string, count int) string {
	if count == 1 {
		return singular
	}
	return pluralForm
}

// StalenessConfig holds configurable staleness thresholds.
type StalenessConfig struct {
	WarnDays     int // Default: 5
	CriticalDays int // Default: 10
}
