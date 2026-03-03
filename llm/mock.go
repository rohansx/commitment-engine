package llm

import (
	"context"
	"strings"
)

// MockProvider is a deterministic test double for Provider.
// Configure responses keyed by content substrings; unmatched content
// falls through to the Fallback value.
type MockProvider struct {
	// Responses maps content substrings to pre-configured results.
	// The first matching key wins (iteration order is map-random, so use
	// unique substrings to avoid ambiguity in tests).
	Responses map[string]ClassificationResult

	// Fallback is returned when no Responses key matches.
	Fallback ClassificationResult

	// CallCount tracks how many Classify calls have been made (for assertions).
	CallCount int
}

// NewMock returns a MockProvider with an empty response map and a safe
// fallback (non-commitment, high confidence).
func NewMock() *MockProvider {
	return &MockProvider{
		Responses: make(map[string]ClassificationResult),
		Fallback: ClassificationResult{
			IsCommitment:    false,
			Type:            "none",
			Confidence:      0.95,
			RejectionReason: "mock fallback: no matching pattern",
		},
	}
}

// WithResponse registers a result for any content containing the given
// substring. Calls can be chained for test setup.
func (m *MockProvider) WithResponse(substring string, result ClassificationResult) *MockProvider {
	m.Responses[substring] = result
	return m
}

// Classify returns the first matching pre-configured result, or the Fallback.
func (m *MockProvider) Classify(_ context.Context, _, content string) (ClassificationResult, error) {
	m.CallCount++
	for pattern, result := range m.Responses {
		if strings.Contains(content, pattern) {
			return result, nil
		}
	}
	return m.Fallback, nil
}
