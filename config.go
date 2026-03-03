package commitment

// Config holds global configuration for the commitment engine.
// All fields have sensible defaults; only set what differs from the defaults.
type Config struct {
	// LLMModel is the model name passed to the LLM provider.
	// Default: "claude-opus-4-6"
	LLMModel string

	// ConfidenceThreshold is the minimum confidence score (0.0-1.0) for a
	// commitment to be emitted as NewCommitments instead of ReviewQueue.
	// Default: 0.75
	ConfidenceThreshold float64

	// RiskThreshold is the minimum risk score (0-100) for a commitment to
	// appear in RiskAlerts.
	// Default: 40
	RiskThreshold int

	// MaxRetries is the number of times the LLM provider will retry on a
	// malformed response before returning an error.
	// Default: 3
	MaxRetries int

	// StalenessWarnDays is the number of days of silence before the staleness
	// dimension emits a "last update N days ago" factor.
	// Default: 5
	StalenessWarnDays int

	// StalenessCriticalDays is the number of days of silence before the
	// staleness dimension emits "no activity in N days" (max points).
	// Default: 10
	StalenessCriticalDays int
}

// DefaultConfig returns a Config populated with safe production defaults.
func DefaultConfig() Config {
	return Config{
		LLMModel:              "claude-opus-4-6",
		ConfidenceThreshold:   0.75,
		RiskThreshold:         40,
		MaxRetries:            3,
		StalenessWarnDays:     5,
		StalenessCriticalDays: 10,
	}
}
