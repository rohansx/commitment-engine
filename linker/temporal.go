package linker

import (
	"time"

	commitment "github.com/cosassistant/commitment-engine"
)

// TimeRange defines a window for evidence matching.
type TimeRange struct {
	Start time.Time
	End   time.Time
}

// Contains returns true if t falls within the range (inclusive).
func (tr TimeRange) Contains(t time.Time) bool {
	return !t.Before(tr.Start) && !t.After(tr.End)
}

// DaysSinceLastEvidence returns the number of full days since the most recent
// evidence timestamp. Returns -1 if evidence is empty.
func DaysSinceLastEvidence(evidence []commitment.Evidence) int {
	if len(evidence) == 0 {
		return -1
	}
	latest := evidence[0].Timestamp
	for _, e := range evidence[1:] {
		if e.Timestamp.After(latest) {
			latest = e.Timestamp
		}
	}
	return int(time.Since(latest).Hours() / 24)
}

// MostRecentEvidence returns the evidence item with the latest timestamp.
// Returns zero-value Evidence if the slice is empty.
func MostRecentEvidence(evidence []commitment.Evidence) commitment.Evidence {
	if len(evidence) == 0 {
		return commitment.Evidence{}
	}
	latest := evidence[0]
	for _, e := range evidence[1:] {
		if e.Timestamp.After(latest.Timestamp) {
			latest = e
		}
	}
	return latest
}

// IsSilent returns true if no evidence has been seen within windowDays.
func IsSilent(evidence []commitment.Evidence, windowDays int) bool {
	days := DaysSinceLastEvidence(evidence)
	return days < 0 || days >= windowDays
}
