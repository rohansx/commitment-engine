// Package llm defines the LLM provider interface and the canonical structured
// output type used for commitment classification.
package llm

import "context"

// ClassificationResult is the structured output returned by any LLM provider
// when classifying a signal. All providers must return this exact shape.
type ClassificationResult struct {
	IsCommitment    bool    `json:"is_commitment"`
	Type            string  `json:"type"`             // "hard", "soft", "dependency", "deadline_change", "none"
	Confidence      float64 `json:"confidence"`       // 0.0-1.0
	Statement       string  `json:"statement"`        // Normalized commitment text
	Owner           string  `json:"owner"`            // Inferred owner (may be empty)
	Deadline        string  `json:"deadline"`         // ISO date string or empty
	Reasoning       string  `json:"reasoning"`        // Why classified as commitment
	RejectionReason string  `json:"rejection_reason"` // Why rejected (if !IsCommitment)
}

// Provider abstracts the LLM backend. Swap providers without changing
// pipeline code.
type Provider interface {
	// Classify sends the system prompt + user content to the LLM and returns
	// a structured ClassificationResult.
	Classify(ctx context.Context, systemPrompt, content string) (ClassificationResult, error)
}
