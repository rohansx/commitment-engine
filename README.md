# commitment-engine

A Go library that detects, tracks, and risk-scores commitments in engineering team communication — Slack messages, Jira comments, meeting transcripts, and more.

```
"I'll ship the payments API by March 15"  →  hard commitment, owner: alex, deadline: 2026-03-15
"Sure, I'll just rewrite everything 🙄"   →  rejected (sarcasm)
"We're blocked on the auth team"          →  dependency signal
```

Every claim is backed by a citation. Nothing is sent without human approval.

---

## Features

- **Hybrid classifier** — fast rule engine first, LLM only for ambiguous cases
- **Commitment types** — `hard`, `soft`, `dependency`, `deadline_change`
- **Multi-dimensional risk scoring** — temporal, staleness, dependency, conflict, cascading (0–100)
- **Citation compiler** — iron rule: no evidence = no claim
- **Provider-agnostic** — Anthropic Claude (default), OpenAI, or any custom backend
- **Zero storage opinion** — the engine returns structured data; you store it
- **Human-in-the-loop** — engine drafts nudges, humans approve and send

---

## Install

```bash
go get github.com/rohansx/commitment-engine
```

Requires Go 1.23+.

---

## Quick start

```go
package main

import (
    "context"
    "fmt"

    commitment "github.com/rohansx/commitment-engine"
    "github.com/rohansx/commitment-engine/citation"
    "github.com/rohansx/commitment-engine/classifier"
    "github.com/rohansx/commitment-engine/framer"
    "github.com/rohansx/commitment-engine/linker"
    "github.com/rohansx/commitment-engine/llm"
    "github.com/rohansx/commitment-engine/scorer"
    "github.com/rohansx/commitment-engine/timing"
)

func main() {
    // Use the Anthropic provider (set ANTHROPIC_API_KEY)
    provider := llm.NewAnthropic(os.Getenv("ANTHROPIC_API_KEY"), "", 3)

    cfg := commitment.DefaultConfig()
    engine, _ := commitment.NewEngine(cfg,
        commitment.WithClassifier(classifier.New(classifier.Config{Provider: provider})),
        commitment.WithLinker(linker.New()),
        commitment.WithScorer(scorer.New(scorer.DefaultConfig())),
        commitment.WithCitation(citation.New(nil)),
        commitment.WithTimer(timing.New()),
        commitment.WithFramer(framer.New()),
    )

    output, _ := engine.Process(context.Background(), commitment.Batch{
        Signals: []commitment.Signal{
            {
                ID:      "msg-001",
                Source:  "slack",
                Author:  "alex",
                Content: "I'll ship the payments API by March 15",
            },
        },
    })

    for _, c := range output.NewCommitments {
        fmt.Printf("[%s] %s (confidence: %.0f%%)\n", c.Type, c.Statement, c.Confidence*100)
    }
}
```

Run the included example with a mock provider (no API key needed):

```bash
go run examples/basic/main.go
```

---

## Architecture

```
Signal (raw input)
    ↓
Classifier  ──── rules engine (fast path)
            ──── LLM provider (ambiguous cases)
            ──── verification pass (70–90% confidence band)
    ↓
Commitment (structured, typed, confidence-scored)
    ↓
Linker      ──── fuzzy name matching (Levenshtein)
            ──── topic overlap (Jaccard)
            ──── silence detection
    ↓
Evidence[]  (sentiment-annotated signals)
    ↓
Scorer      ──── temporal (deadline proximity)
            ──── staleness (days since last activity)
            ──── dependency (unresolved blockers)
            ──── conflict (contradictory signals)
            ──── cascading (downstream impact)
    ↓
RiskAssessment (0–100 score, plain-language explanation, citations)
    ↓
Citation Compiler  ──── iron rule: no evidence = no claim
    ↓
Timer / Framer     ──── when to surface + how to word it (v0.2.0)
    ↓
ProcessOutput
```

### Process output

```go
type ProcessOutput struct {
    NewCommitments     []Commitment     // Newly detected
    UpdatedCommitments []Commitment     // Status/risk changed
    RiskAlerts         []RiskAssessment // At/above risk threshold
    SuggestedNudges    []Nudge          // Drafted, not sent
    BriefItems         []BriefItem      // Daily/weekly digest
    ReviewQueue        []Commitment     // Low confidence, needs human
}
```

---

## Risk scoring

| Score | Level | Action |
|-------|-------|--------|
| 0–39 | `on_track` | Monitor |
| 40–64 | `at_risk` | Include in brief |
| 65–79 | `overdue` | Active intervention |
| 80–100 | `critical` | Immediate escalation |

Every score maps to named factors:

```
At risk: 3 days to deadline, last update 6 days ago, deadline imminent with no recent activity.
```

---

## LLM providers

```go
// Anthropic Claude (default)
llm.NewAnthropic(apiKey, "claude-opus-4-6", 3)

// OpenAI
llm.NewOpenAI(apiKey, "gpt-4o", 3)

// Mock (for tests — no API calls)
mock := llm.NewMock().
    WithResponse("payments API", llm.ClassificationResult{
        IsCommitment: true, Type: "hard", Confidence: 0.95,
    })
```

---

## Testing

```bash
# All tests (no API calls, uses mock provider)
go test ./...

# With real LLM validation
ANTHROPIC_API_KEY=sk-ant-... go test ./... -tags=integration
```

---

## Configuration

```go
cfg := commitment.Config{
    LLMModel:              "claude-opus-4-6", // default
    ConfidenceThreshold:   0.75,              // below this → ReviewQueue
    RiskThreshold:         40,                // above this → RiskAlerts
    MaxRetries:            3,
    StalenessWarnDays:     5,
    StalenessCriticalDays: 10,
}
```

Per-batch overrides:

```go
threshold := 0.85
batch.Config = &commitment.BatchConfig{
    ConfidenceThreshold: &threshold,
}
```

---

## Roadmap

| Version | Theme | Status |
|---------|-------|--------|
| v0.1.0 | Core pipeline: classify → link → score → cite | ✅ Released |
| v0.2.0 | Timing engine + Nudge framer + More examples | Planned |
| v0.3.0 | Local LLM (Ollama) + Plugin system | Planned |
| v0.4.0 | Pattern learning + Multi-language | Planned |
| v1.0.0 | Production-ready + CoS commercial launch | Planned |

See [docs/roadmap.md](docs/roadmap.md) for full details.

---

## Design principles

1. **Human-in-the-loop** — the engine never auto-sends nudges or auto-confirms commitments
2. **Citation-first** — every output claim requires a source evidence link
3. **No personal reliability scores** — tracks commitment categories, not individual people
4. **Transparent scoring** — every risk point maps to a named, auditable factor
5. **Storage-agnostic** — returns structured data; you choose the persistence layer

---

## License

MIT — see [LICENSE](LICENSE).
