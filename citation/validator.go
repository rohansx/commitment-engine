package citation

import (
	"log"

	commitment "github.com/cosassistant/commitment-engine"
)

// Validate enforces the iron rule: every claim in output must have at least
// one citation. Returns only citations that resolve to evidence.
//
// Usage: call this before returning any output that includes claims.
func Validate(citations []commitment.Citation, evidence []commitment.Evidence) []commitment.Citation {
	if len(evidence) == 0 {
		// No evidence → no claims can be made
		return []commitment.Citation{}
	}

	valid := make([]commitment.Citation, 0, len(citations))
	evidenceURLs := make(map[string]bool)
	for _, ev := range evidence {
		if ev.SourceURL != "" {
			evidenceURLs[ev.SourceURL] = true
		}
	}

	for _, c := range citations {
		if c.SourceURL == "" {
			log.Printf("citation validator: dropped citation with no SourceURL (claim=%q)", c.Claim)
			continue
		}
		if !evidenceURLs[c.SourceURL] {
			log.Printf("citation validator: dropped citation pointing to unknown source (claim=%q, url=%q)", c.Claim, c.SourceURL)
			continue
		}
		valid = append(valid, c)
	}
	return valid
}
