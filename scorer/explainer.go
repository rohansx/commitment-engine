package scorer

import (
	"fmt"
	"strings"
)

// buildExplanation generates a plain-English summary from the level and factors.
func buildExplanation(level string, factors []string) string {
	nonEmpty := make([]string, 0, len(factors))
	for _, f := range factors {
		if f != "" {
			nonEmpty = append(nonEmpty, f)
		}
	}

	if len(nonEmpty) == 0 {
		if level == "on_track" {
			return "On track. No risk factors identified."
		}
		return fmt.Sprintf("%s.", capitalize(level))
	}

	joined := joinFactors(nonEmpty)

	switch level {
	case "on_track":
		return fmt.Sprintf("On track. %s", joined)
	case "at_risk":
		return fmt.Sprintf("At risk: %s", joined)
	case "overdue":
		return fmt.Sprintf("Overdue: %s", joined)
	case "critical":
		return fmt.Sprintf("Critical: %s", joined)
	default:
		return joined
	}
}

// joinFactors formats a factor slice into a readable sentence.
// e.g. ["A", "B", "C"] → "A, B, C."
func joinFactors(factors []string) string {
	if len(factors) == 0 {
		return ""
	}
	s := strings.Join(factors, ", ")
	if !strings.HasSuffix(s, ".") {
		s += "."
	}
	return s
}

// capitalize upper-cases the first rune of s.
func capitalize(s string) string {
	if s == "" {
		return s
	}
	runes := []rune(s)
	runes[0] -= 32 // works for ASCII lower → upper
	return string(runes)
}
