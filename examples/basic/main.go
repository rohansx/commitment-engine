// Package main demonstrates basic commitment-engine usage using the mock LLM
// provider — no API key required.
//
// Run: go run examples/basic/main.go
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	commitment "github.com/cosassistant/commitment-engine"
	"github.com/cosassistant/commitment-engine/citation"
	"github.com/cosassistant/commitment-engine/classifier"
	"github.com/cosassistant/commitment-engine/framer"
	"github.com/cosassistant/commitment-engine/linker"
	"github.com/cosassistant/commitment-engine/llm"
	"github.com/cosassistant/commitment-engine/scorer"
	"github.com/cosassistant/commitment-engine/timing"
)

func main() {
	ctx := context.Background()

	// --- Build mock LLM provider with pre-configured responses ---
	mock := llm.NewMock().
		WithResponse("payments API", llm.ClassificationResult{
			IsCommitment: true,
			Type:         "hard",
			Confidence:   0.95,
			Statement:    "Ship payments API by March 15",
			Owner:        "alex",
			Deadline:     "2026-03-15",
			Reasoning:    "explicit commitment with named owner and firm date",
		}).
		WithResponse("aiming for end of sprint", llm.ClassificationResult{
			IsCommitment: true,
			Type:         "soft",
			Confidence:   0.80,
			Statement:    "Complete dashboard feature by end of sprint",
			Owner:        "sarah",
			Reasoning:    "aspirational language with sprint-level timeline",
		}).
		WithResponse("blocked on", llm.ClassificationResult{
			IsCommitment: true,
			Type:         "dependency",
			Confidence:   0.88,
			Statement:    "Blocked on auth team API changes",
			Owner:        "james",
			Reasoning:    "explicit blocker signal",
		})

	// Use default fallback (non-commitment) for anything else
	mock.Fallback = llm.ClassificationResult{
		IsCommitment:    false,
		Type:            "none",
		Confidence:      0.92,
		RejectionReason: "not a commitment",
	}

	// --- Build engine components ---
	cls := classifier.New(classifier.Config{
		Provider:            mock,
		ConfidenceThreshold: 0.75,
	})

	cfg := commitment.DefaultConfig()
	engine, err := commitment.NewEngine(cfg,
		commitment.WithClassifier(cls),
		commitment.WithLinker(linker.New()),
		commitment.WithScorer(scorer.New(scorer.DefaultConfig())),
		commitment.WithCitation(citation.New(nil)),
		commitment.WithTimer(timing.New()),
		commitment.WithFramer(framer.New()),
	)
	if err != nil {
		log.Fatalf("failed to create engine: %v", err)
	}

	// --- Build a batch of signals ---
	now := time.Now()
	batch := commitment.Batch{
		Signals: []commitment.Signal{
			{
				ID:        "sig-001",
				Source:    "slack",
				Author:    "alex",
				Content:   "I'll ship the payments API by March 15",
				Timestamp: now.Add(-2 * time.Hour),
				URL:       "https://slack.com/archives/C123/p001",
				Channel:   "#eng",
			},
			{
				ID:        "sig-002",
				Source:    "slack",
				Author:    "sarah",
				Content:   "We're aiming for end of sprint for the dashboard",
				Timestamp: now.Add(-1 * time.Hour),
				URL:       "https://slack.com/archives/C123/p002",
				Channel:   "#product",
			},
			{
				ID:        "sig-003",
				Source:    "slack",
				Author:    "james",
				Content:   "We're blocked on the auth team's API changes",
				Timestamp: now.Add(-30 * time.Minute),
				URL:       "https://slack.com/archives/C123/p003",
				Channel:   "#eng",
			},
			{
				ID:        "sig-004",
				Source:    "slack",
				Author:    "pm",
				Content:   "Can we get this done by Friday?",
				Timestamp: now.Add(-15 * time.Minute),
				URL:       "https://slack.com/archives/C123/p004",
				Channel:   "#product",
			},
			{
				ID:        "sig-005",
				Source:    "slack",
				Author:    "alex",
				Content:   "Sure, I'll just rewrite the entire codebase by tomorrow 🙄",
				Timestamp: now.Add(-5 * time.Minute),
				URL:       "https://slack.com/archives/C123/p005",
				Channel:   "#eng",
			},
		},
	}

	// --- Process the batch ---
	fmt.Println("=== commitment-engine v0.1.0 — basic example ===")
	fmt.Println()
	fmt.Printf("Processing %d signals...\n\n", len(batch.Signals))

	output, err := engine.Process(ctx, batch)
	if err != nil {
		log.Fatalf("Process error: %v", err)
	}

	// --- Print results ---
	fmt.Printf("New commitments detected: %d\n", len(output.NewCommitments))
	for _, c := range output.NewCommitments {
		fmt.Printf("  [%s] %q (owner: %s, confidence: %.0f%%)\n",
			c.Type, c.Statement, c.Owner, c.Confidence*100)
		if c.Deadline != nil {
			fmt.Printf("        Deadline: %s\n", c.Deadline.Format("2006-01-02"))
		}
		if c.Risk != nil {
			fmt.Printf("        Risk: %s (score: %d)\n", c.Risk.Level, c.Risk.Score)
		}
	}

	fmt.Printf("\nReview queue (low confidence): %d\n", len(output.ReviewQueue))
	for _, c := range output.ReviewQueue {
		fmt.Printf("  [?] %q (confidence: %.0f%%)\n", c.Statement, c.Confidence*100)
	}

	fmt.Printf("\nRisk alerts: %d\n", len(output.RiskAlerts))
	for _, r := range output.RiskAlerts {
		fmt.Printf("  %s (score: %d): %s\n", r.Level, r.Score, r.Explanation)
	}

	// --- JSON output ---
	fmt.Println("\n=== Full JSON output ===")
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(output); err != nil {
		log.Fatalf("JSON encode error: %v", err)
	}
}
