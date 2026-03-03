# commitment-engine: Architecture

**Version:** 1.0 — March 2026

---

## Overview

commitment-engine is a **six-component sequential pipeline** that processes raw signals into structured, cited, actionable commitment intelligence.

Each component is:
- **Independently testable** — unit tests with golden files, no LLM calls needed for deterministic tests
- **Pluggable** — interfaces allow swapping implementations (e.g., rule-based vs. LLM-based classifier)
- **Stateless** — components don't maintain internal state between calls; all context is passed via structs

---

## The Full Pipeline

```
┌─────────────────────────────────────────────────────────────────┐
│                        engine.Process(batch)                     │
│                                                                  │
│  ┌──────────┐   ┌────────┐   ┌────────┐   ┌────────┐           │
│  │Classifier│──▶│ Linker │──▶│ Scorer │──▶│ Timer  │           │
│  └──────────┘   └────────┘   └────────┘   └────────┘           │
│       │              │            │             │                │
│       ▼              ▼            ▼             ▼                │
│  ┌──────────┐   ┌────────────────────────────────┐              │
│  │  Framer  │──▶│      Citation Compiler         │              │
│  └──────────┘   └────────────────────────────────┘              │
│                              │                                   │
│                              ▼                                   │
│                     engine.Output{                               │
│                       NewCommitments,                            │
│                       UpdatedCommitments,                        │
│                       RiskAlerts,                                │
│                       SuggestedNudges,                           │
│                       BriefItems,                                │
│                       ReviewQueue,                               │
│                     }                                            │
└─────────────────────────────────────────────────────────────────┘
```

---

## Component 1: Commitment Classifier

**Purpose:** Determine whether a signal contains a genuine commitment and extract its properties.

**Architecture: Hybrid rule-based + LLM approach.**

```
Signal
  │
  ├─▶ Rule Engine (regex, keywords, negation)
  │         │
  │         ├── High confidence (>90%)? → Return result, skip LLM
  │         └── Ambiguous? → Pass to LLM
  │
  └─▶ LLM Classifier (structured output, instructor-go)
            │
            ├── Medium confidence (70-90%)? → Follow-up verification call
            └── Low confidence (<70%)? → Route to human review queue
```

**Why hybrid?**
- Rules catch obvious patterns in microseconds (regex for dates, keyword triggers, negation)
- LLM handles ambiguity: sarcasm, hedging, multi-sentence commitments
- Rules reduce LLM API cost — only call the LLM for genuinely ambiguous cases

**The Classification Spectrum:**

| Input | Classification | Confidence |
|-------|---------------|------------|
| "I'll ship the payments API by March 15" | Hard commitment | 95% |
| "We're aiming to have the TRD done by end of sprint" | Soft commitment | 70% |
| "We're blocked on the auth team's API changes" | Dependency signal | 85% |
| "Actually, we pushed the launch to March 22" | Deadline change | 90% |
| "We should probably look at caching sometime" | Not a commitment | 15% |
| "Sure, I'll just rewrite the whole thing by tomorrow 🙄" | Not a commitment (sarcasm) | 5% |
| "Can we get this done by Friday?" | Not a commitment (directive) | 10% |

---

## Component 2: Evidence Linker

**Purpose:** Correlate a detected commitment with all related signals to build a "prosecution and defense case."

**Matching Strategy: Fuzzy multi-signal correlation.**

```
Commitment: "Ship payments API v2 by March 15" (owner: Alex)

Search across all recent signals for:
  - Same owner (Alex) + related keywords (payments, API, v2)
  - Same Jira key (if mentioned: JIR-234)
  - Same topic cluster (payments, billing, checkout)
  - Same time window (signals within 2 weeks of commitment)

Classify each match:
  [+] SUPPORTING:    Jira ticket moved to "In Review"
  [-] CONTRADICTING: Another message says "auth isn't done"
  [?] ABSENT:        No commits in 5 days, no standup mention
```

**Silence is a signal.** If a commitment owner hasn't generated any activity signals in a configurable number of days, that absence becomes evidence for the risk scorer.

**Entity Resolution (MVP — simple cascade):**
1. Exact matching — Jira keys (JIR-234), @mentions, channel names
2. Fuzzy matching — Levenshtein distance on names, keyword overlap on topics
3. Temporal proximity — signals within the same thread or time window get higher linkage scores

Full embedding-based entity resolution is a v0.3+ enhancement.

---

## Component 3: Risk Scorer

**Purpose:** Produce a 0-100 risk score with a plain-language explanation and citation trail.

**Six Risk Dimensions:**

| Dimension | What It Measures | Max Score |
|-----------|-----------------|-----------|
| Temporal | Time remaining vs. deadline proximity | 25 |
| Staleness | Days since last evidence of progress | 20 |
| Dependency | Unresolved blockers from other teams | 15 (×N) |
| Pattern | Historical reliability of similar commitments | 15 |
| Conflict | Contradictory signals (owner says "on track" but Jira hasn't moved) | 15 |
| Cascading | Downstream commitments blocked by this one | 10 |

**Risk Levels:**

| Score | Level | Meaning |
|-------|-------|---------|
| 0-39 | on_track | No action needed |
| 40-64 | at_risk | Monitor closely, consider nudge |
| 65-79 | overdue | Active intervention needed |
| 80-100 | critical | Immediate escalation |

**Design decision:** Rule-based, not neural network. Every point in the score maps to a named factor with a plain-language explanation: "8 days since last evidence, 3 days to deadline, 1 unresolved dependency." A VP can understand and verify this. A neural network cannot be explained in 30 seconds.

---

## Component 4: Timing Engine

**Purpose:** Decide **when** to surface a risk — too early destroys trust, too late destroys value.

**Decision Rules (in priority order):**

```
1. Is this commitment in cooldown? → Wait
2. Are we in quiet hours? → Defer to today_brief
3. Critical risk + cascading impact? → Surface immediately
4. At-risk + deadline ≤ 5 days? → Surface in today_brief
5. Score ≥ 40? → Include in weekly brief
6. Default → Monitor, don't surface
```

**Anti-spam controls:**
- Cooldown period: minimum N days between nudges per commitment (default: 3)
- Rate limit: maximum N nudges per person per week (default: 3)
- Quiet hours: no nudges outside configured working hours
- Escalation ladder: gentle → direct → stakeholder CC

---

## Component 5: Nudge Framer

**Purpose:** Generate context-aware draft messages adapted to relationship and situation.

**Tone Selection Matrix:**

| Situation | Prior Nudges | Relationship | Tone |
|-----------|-------------|-------------|------|
| First check-in | 0 | Peer | Gentle, offer help |
| Approaching deadline | 1 | Manager | Direct, request sync |
| Dependency blocked | 0 | Cross-team | Informational |
| Stakeholder update | 0 | Broadcast | Neutral announcement |

**Framing principles (from Goffman's frame analysis):**
- Technical delays → natural frame: "The build pipeline is extending the timeline" — blame the process, not the person
- Activity delays → social frame: "Your pending review is blocking three developers" — invoke shared responsibility

**Every nudge draft includes citations.** Claims like "you're behind" link to the specific evidence that shows it.

---

## Component 6: Citation Compiler

**Purpose:** Ensure every output claim is traceable to a source. The trust backbone.

**The iron rule:** If the citation compiler cannot find evidence for a claim, that claim is **dropped** from the output. The engine says "insufficient evidence" rather than making an unsupported assertion.

```
claims → find_supporting_evidence() → Citations
                     │
                     └── No evidence found?
                              → Drop claim from output
                              → Mark as "insufficient evidence"
```

This is what "citations, not surveillance" means in practice.

---

## Concurrency Model

The engine uses Go goroutines to process signal batches concurrently:

```
Batch of N signals
       │
       ├─▶ goroutine: classify signal[0]
       ├─▶ goroutine: classify signal[1]
       ├─▶ goroutine: classify signal[2]
       │   ...
       └─▶ goroutine: classify signal[N]
                 │
                 └─▶ WaitGroup.Wait()
                           │
                           └─▶ Sequential: link → score → time → frame → cite
```

Classification is parallelized (each signal is independent). Downstream pipeline stages run sequentially per commitment (they depend on prior stage output).

---

## Repository Structure

```
commitment-engine/
├── engine.go                        # Engine struct + Process() orchestrator
├── config.go                        # Configuration types + defaults
├── types.go                         # All core types
│
├── classifier/
│   ├── classifier.go                # Classify() interface
│   ├── rules.go                     # Rule-based pattern matchers
│   ├── prompts.go                   # LLM prompt templates
│   ├── confidence.go                # Confidence calculation
│   ├── verification.go              # Follow-up verification
│   └── classifier_test.go           # 200+ test patterns
│
├── linker/
│   ├── linker.go                    # Correlation engine
│   ├── fuzzy.go                     # Fuzzy matching
│   ├── temporal.go                  # Temporal fact tracking
│   └── linker_test.go
│
├── scorer/
│   ├── scorer.go                    # Multi-dimensional risk scoring
│   ├── dimensions.go                # Individual dimension implementations
│   ├── explainer.go                 # Plain-language explanation generator
│   └── scorer_test.go
│
├── timing/
│   ├── timing.go                    # Surface/wait decisions
│   ├── cooldown.go                  # Anti-spam rate limiting
│   └── timing_test.go
│
├── framer/
│   ├── framer.go                    # Context-aware message generation
│   ├── templates.go                 # Tone templates
│   └── framer_test.go
│
├── citation/
│   ├── citation.go                  # Evidence → citation mapping
│   ├── validator.go                 # No-citation-no-claim enforcement
│   └── citation_test.go
│
├── llm/
│   ├── provider.go                  # LLMProvider interface
│   ├── anthropic.go                 # Anthropic Claude implementation
│   ├── openai.go                    # OpenAI fallback
│   ├── ollama.go                    # Local model (Ollama)
│   └── mock.go                      # Mock for testing
│
├── testdata/
│   ├── slack_messages.json          # 200+ pattern Slack messages
│   ├── jira_tickets.json            # Sample Jira data
│   ├── expected_commitments.json    # Expected classification results
│   ├── expected_risks.json          # Expected risk assessments
│   └── sarcasm_hedging.json         # Edge cases
│
├── examples/
│   ├── basic/main.go                # Simplest usage
│   ├── cli/main.go                  # CLI: pipe Slack export → commitments
│   ├── slack-bot/main.go            # Slack bot using the engine
│   ├── webhook/main.go              # HTTP webhook server
│   └── full-pipeline/main.go        # End-to-end example
│
└── docs/
    ├── product-overview.md
    ├── architecture.md              # This file
    ├── tech-spec.md
    ├── data-models.md
    ├── risk-scoring.md
    ├── hallucination-mitigation.md
    ├── nudging-system.md
    ├── open-source-strategy.md
    ├── roadmap.md
    └── contributing.md
```

---

## LLM Provider Abstraction

The engine is LLM-agnostic via interface:

```go
type LLMProvider interface {
    Classify(ctx context.Context, prompt string, schema interface{}) ([]byte, error)
    Generate(ctx context.Context, prompt string) (string, error)
}
```

**Default: Anthropic Claude.** Reasons:
- Best structured output reliability in testing
- Official Go SDK is mature (v1.19+, structured output support since v1.17)
- Extended thinking capability useful for complex classification
- BYO API key model = no vendor lock-in

**Fallback: OpenAI** (official Go SDK, `openai/openai-go`)

**Local: Ollama** (OpenAI-compatible endpoint, no API cost, v0.3+ feature)

---

## Storage Opinion: None

The engine has **no opinion about storage.** It accepts signals as input structs and returns structured output structs. The consuming application (CoS Assistant or a custom integration) decides:
- SQLite for single-user CLI tools
- Postgres for multi-tenant SaaS
- In-memory for testing or streaming pipelines
- Redis for caching commitment state

This is intentional. An opinionated storage layer would prevent embedding the engine in systems that already have storage.

---

## Configuration

```go
type Config struct {
    LLMProvider     string        // "anthropic", "openai", "ollama"
    LLMKey          string        // API key (or empty for local)
    LLMEndpoint     string        // Override for Ollama or custom endpoints
    LLMModel        string        // e.g., "claude-opus-4-6", "gpt-4o"

    ConfidenceThreshold float64   // Below this → human review queue (default: 0.7)
    RiskThreshold       int       // Above this → surface as at_risk (default: 40)
    CriticalThreshold   int       // Above this → immediate surface (default: 80)

    CooldownDays        int       // Min days between nudges per commitment (default: 3)
    MaxNudgesPerWeek    int       // Max nudges per person per week (default: 3)

    Timezone            string    // For quiet hours (default: "UTC")
    QuietHoursStart     int       // Hour (0-23) to start quiet period (default: 19)
    QuietHoursEnd       int       // Hour (0-23) to end quiet period (default: 8)

    SilenceThresholdDays int      // Days of silence = staleness signal (default: 5)
}
```
