# commitment-engine: Technical Specification

**Version:** 1.0 — March 2026
**Language:** Go 1.23+
**License:** MIT

---

## Language Decision: Why Go

This was researched using 2025-2026 benchmark data. The answer for this specific project is **Go**, with the door open to Rust for specific hot paths later.

### Benchmark Comparison

| Factor | Go | Rust | Python |
|--------|-----|------|--------|
| LLM API orchestration | Excellent — goroutines handle concurrent API calls natively | Excellent — async/await with Tokio | Adequate with asyncio, GIL limits CPU parallelism |
| Single binary deployment | Yes — `go build` produces one static binary | Yes — even smaller binaries | No — requires runtime, venv, 800+ packages |
| Memory usage | 20-50MB typical | 10-30MB (best in class) | 200-500MB+ under load |
| Development speed | Fast — productive in days-weeks | Slow — borrow checker takes months | Fastest to prototype, slowest to harden |
| Concurrency model | Goroutines — trivial, lightweight, battle-tested | Tokio async — powerful but steep learning curve | asyncio works for I/O, GIL blocks CPU work |
| LLM SDK maturity | Official Anthropic Go SDK v1.19+, official OpenAI Go SDK | Growing but smaller ecosystem | Dominant — LangChain, every SDK is Python-first |
| Type safety for structured output | Strong — instructor-go enforces JSON schemas at compile time | Strongest — compile-time guarantees | Weak — runtime errors, type hints optional |
| 2026 benchmark | Go-based Bifrost: sub-50ms p95 at 10K RPS, 120MB memory | Rust VidaiServer: best raw perf, flattest latency curve | LiteLLM: +5,788ms overhead at same load |

### The Decision Rationale

**1. This is an LLM orchestration workload, not computation.**
The engine calls external LLM APIs, waits for responses, and processes structured JSON. Go's goroutines handle this concurrently with trivial code. Rust's raw speed advantage is irrelevant when the bottleneck is network latency to LLM providers.

**2. 2-person team, 4-week timeline.**
Rust's learning curve (the community itself recommends "plan for 4-6 months" for migration projects) would consume the entire project timeline. Go is productive in days for any C-family developer.

**3. Single binary deployment is a product feature.**
For an open-source library and self-hosted product, `go build` → one file → run it is a distribution advantage. This matters for adoption.

**4. Official SDK support is now mature.**
Anthropic's official Go SDK (`anthropics/anthropic-sdk-go`) reached v1.19 with structured output support, tool use, and streaming. OpenAI's official Go SDK is similarly mature. The "Python has better AI libraries" argument no longer applies to LLM API consumption.

**5. Ecosystem is production-ready.**
Assembled built their entire LLM pipeline in Go at millions of requests. ByteDance built Eino (a full LangChain-equivalent framework) in Go. Google's official Go blog covers LLM-powered application patterns.

### When to Reconsider

- **Local model inference:** Rust's `rig` and `burn` libraries offer better local inference performance
- **CPU-bound bottlenecks:** SVO extraction or embedding computation could be faster in Rust; call via CGo or subprocess
- **Python ML libraries:** for fine-tuning classifiers, Python remains necessary; the engine can call Python scripts for ML tasks

---

## Core Dependencies

### Production (minimal)

```toml
# go.mod
require (
    github.com/anthropics/anthropic-sdk-go  v1.19+   # Official Anthropic SDK
    github.com/openai/openai-go             latest   # Official OpenAI SDK (fallback)
    github.com/google/uuid                  v1.6+    # ID generation
    github.com/567-labs/instructor-go       latest   # Structured LLM output enforcement
)
```

That's it for the core library. No web framework, no database driver, no heavy ML libraries.

### Optional (for examples/)

```toml
github.com/mattn/go-sqlite3    # SQLite driver for persistence example
github.com/go-chi/chi/v5       # HTTP router for webhook example
github.com/slack-go/slack       # Slack API client for bot example
```

### Explicitly NOT Used

| Tool | Why Not |
|------|---------|
| LangChain/LangGraph | Python orchestration framework; we build a focused Go pipeline |
| spaCy/NLTK/Stanza | Python NLP; not needed when LLM handles linguistic analysis |
| PyTorch/TensorFlow | No model training in the engine; we consume LLM APIs |
| Docker/Kubernetes | The engine is a library, not a service |

---

## LLM Provider Interface

```go
// LLMProvider abstracts the LLM backend — swap without changing pipeline code
type LLMProvider interface {
    Classify(ctx context.Context, prompt string, schema interface{}) ([]byte, error)
    Generate(ctx context.Context, prompt string) (string, error)
}
```

### Anthropic Implementation (default)

```go
type AnthropicProvider struct {
    client *anthropic.Client
    model  string // default: "claude-opus-4-6"
}

func (p *AnthropicProvider) Classify(ctx context.Context, prompt string, schema interface{}) ([]byte, error) {
    // Uses structured output / tool use to enforce JSON schema
    // Retries up to 3 times on malformed output
    // Temperature=0 for deterministic classification
}
```

### Structured Output Enforcement

Using `instructor-go` or the native Anthropic SDK's structured output:

```go
type ClassificationResult struct {
    IsCommitment    bool    `json:"is_commitment"`
    Type            string  `json:"type" jsonschema:"enum=hard,soft,dependency,deadline_change,none"`
    Confidence      float64 `json:"confidence"`
    Statement       string  `json:"statement"`
    Owner           string  `json:"owner"`
    Deadline        string  `json:"deadline"`
    Reasoning       string  `json:"reasoning"`
    RejectionReason string  `json:"rejection_reason"`
}
```

The LLM **must** return valid JSON matching this schema. If it returns malformed output, the call retries up to 3 times with exponential backoff. This eliminates the "parse the LLM's freeform text" failure mode.

---

## Classification Prompt Engineering

The classifier prompt is the core IP of the engine. It is adapted from the ChatExtract methodology (Polak & Morgan, Nature Communications 2024) which demonstrated ~90% precision and ~88% recall on information extraction tasks.

```
System: You are an expert commitment detector for engineering teams.
You analyze messages for EXPLICIT commitments — statements where
someone promises to deliver something by a specific time.

Classify the message and respond ONLY in JSON matching this schema:
{schema}

INCLUDE as commitments:
- "I'll ship X by Friday" → hard commitment
- "ETA is March 15" → hard commitment
- "We'll have the TRD done by end of sprint" → soft commitment

DO NOT classify as commitments:
- Vague aspirations without timelines
- Sarcasm (look for 🙄, hyperbole, "sure I'll just...")
- Hedging ("I'll try to get to it if I have time")
- Questions or requests ("can we...?", "could you...?")
- Past tense descriptions ("I shipped that yesterday")
- Conditional statements ("if X happens, then maybe Y")

If confidence is below 0.7, explain your uncertainty in reasoning.
```

---

## Risk Scoring Algorithm

```go
func (s *Scorer) Score(c Commitment, evidence []Evidence) RiskAssessment {
    factors := []string{}
    score := 0.0

    // Temporal: deadline proximity
    daysToDue := daysUntil(c.Deadline)
    if daysToDue < 0 {
        score += 25
        factors = append(factors, fmt.Sprintf("Overdue by %d days", -daysToDue))
    } else if daysToDue <= 3 {
        score += 15
        factors = append(factors, fmt.Sprintf("%d days to deadline", daysToDue))
    } else if daysToDue <= 7 {
        score += 8
    }

    // Staleness: last evidence of activity
    lastEvidence := mostRecent(evidence)
    daysSilent := daysSince(lastEvidence.Timestamp)
    if daysSilent > 10 {
        score += 20
        factors = append(factors, fmt.Sprintf("No activity in %d days", daysSilent))
    } else if daysSilent > 5 {
        score += 12
        factors = append(factors, fmt.Sprintf("Last update %d days ago", daysSilent))
    }

    // Compound: close deadline + silence = critical
    if daysToDue <= 3 && daysSilent > 5 {
        score += 15 // Compound bonus
        factors = append(factors, "Deadline imminent with no recent activity")
    }

    // Dependencies
    unresolvedDeps := countUnresolved(c.Dependencies)
    if unresolvedDeps > 0 {
        score += float64(unresolvedDeps) * 10
        factors = append(factors, fmt.Sprintf("%d unresolved dependencies", unresolvedDeps))
    }

    // Conflict detection
    if hasContradictoryEvidence(evidence) {
        score += 15
        factors = append(factors, "Conflicting signals detected")
    }

    // Cascading impact
    downstreamCount := countDependents(c.ID)
    if downstreamCount > 0 {
        score += min(float64(downstreamCount)*5, 10)
        factors = append(factors, fmt.Sprintf("%d commitments depend on this", downstreamCount))
    }

    level := "on_track"
    if score >= 40 { level = "at_risk" }
    if score >= 65 { level = "overdue" }
    if score >= 80 { level = "critical" }

    return RiskAssessment{
        Score:        int(math.Min(score, 100)),
        Level:        level,
        Factors:      factors,
        Explanation:  buildExplanation(level, factors),
        Citations:    buildCitations(evidence),
        CalculatedAt: time.Now(),
    }
}
```

---

## Timing Decision Logic

```go
func (t *Timer) Decide(c Commitment, risk RiskAssessment, history []Nudge) TimingDecision {

    // Rule 1: Respect cooldown
    lastNudge := mostRecentNudge(c.ID, history)
    if lastNudge != nil && daysSince(lastNudge.SentAt) < t.Config.CooldownDays {
        return TimingDecision{ShouldSurface: false, SurfaceIn: "wait"}
    }

    // Rule 2: Respect quiet hours
    if t.isQuietHours(t.Config.Timezone) {
        return TimingDecision{ShouldSurface: false, SurfaceIn: "today_brief"}
    }

    // Rule 3: Critical + cascading = immediate
    if risk.Level == "critical" || (risk.Level == "overdue" && countDependents(c.ID) > 0) {
        return TimingDecision{ShouldSurface: true, SurfaceIn: "now", Urgency: "immediate"}
    }

    // Rule 4: At-risk + approaching deadline = today
    if risk.Level == "at_risk" && daysUntil(c.Deadline) <= 5 {
        return TimingDecision{ShouldSurface: true, SurfaceIn: "today_brief", Urgency: "today"}
    }

    // Rule 5: Moderate risk = weekly brief
    if risk.Score >= 40 {
        return TimingDecision{ShouldSurface: true, SurfaceIn: "this_week", Urgency: "this_week"}
    }

    return TimingDecision{ShouldSurface: false, SurfaceIn: "wait"}
}
```

---

## Testing Strategy

### Unit Tests (no LLM calls)

All components have `_test.go` files using golden file patterns with a mock LLM provider:

```go
func TestClassifier_HardCommitment(t *testing.T) {
    c := classifier.New(classifier.Config{Provider: llm.NewMock()})
    result, err := c.Classify(Signal{
        Content: "I'll ship the payments API by March 15",
        Author:  "alex",
    })
    assert.NoError(t, err)
    assert.True(t, result.IsCommitment)
    assert.Equal(t, "hard", result.Type)
    assert.InDelta(t, 0.95, result.Confidence, 0.1)
}

func TestClassifier_SarcasmRejection(t *testing.T) {
    c := classifier.New(classifier.Config{Provider: llm.NewMock()})
    result, err := c.Classify(Signal{
        Content: "Sure, I'll just rewrite the entire codebase by tomorrow 🙄",
        Author:  "alex",
    })
    assert.NoError(t, err)
    assert.False(t, result.IsCommitment)
    assert.Contains(t, result.RejectionReason, "sarcasm")
}
```

**Coverage targets:**
- 200+ classifier test patterns (hard, soft, dependency, deadline_change, sarcasm, hedging, questions, past tense, conditionals)
- Risk scorer tests with known inputs and expected score ranges
- Timing tests with mock clocks for cooldown/quiet-hour behavior
- Citation validator tests ensuring no-citation-no-claim enforcement

### Integration Tests (gated behind build tag)

```bash
# Default: no API calls, no cost
go test ./...

# Pre-release: real LLM validation
COMMITMENT_ENGINE_LLM_KEY=sk-ant-... go test ./... -tags=integration
```

### Accuracy Benchmarks

| Component | Metric | Target |
|-----------|--------|--------|
| Classifier | Precision | ≥85% |
| Classifier | Recall | ≥80% |
| Classifier | F1 | ≥82% |
| Risk Scorer | Human agreement | ≥75% |
| Framer | Tone appropriateness | Qualitative review |

### Fuzz Testing

```go
func FuzzClassify(f *testing.F) {
    f.Add("I'll ship it by Friday")
    f.Add("")
    f.Add(strings.Repeat("x", 10000))
    f.Fuzz(func(t *testing.T, content string) {
        _, err := classifier.Classify(Signal{Content: content})
        // Must never panic, must always return valid result or error
    })
}
```

### Performance

- Target: <2 seconds per 100 signals on standard hardware (M1/M2 Mac or 4-core Linux)
- LLM calls dominate latency — benchmark with mock provider for pipeline overhead
- Classification runs concurrently via goroutines

---

## Build Plan: 4 Weeks to MVP

### Week 1: Core Types + Classifier

| Owner | Days | Work |
|-------|------|------|
| Dev 1 | 1-2 | Go module init, all type definitions, Engine struct, Config, LLMProvider interface, mock provider |
| Dev 1 | 3-5 | Rule-based classifier — regex patterns, commitment keywords, negation, hedging, sarcasm markers. 100+ unit tests |
| Dev 2 | 1-2 | Anthropic SDK integration, structured output wrapper, retry logic with exponential backoff |
| Dev 2 | 3-5 | LLM-based classifier — prompt engineering, follow-up verification, confidence calibration. 100+ ambiguous pattern tests |

**Deliverable:** `classifier.Classify(Signal) → (*Commitment, error)` with 200+ passing tests.

### Week 2: Linker + Scorer + Citations

| Owner | Days | Work |
|-------|------|------|
| Dev 1 | 1-3 | Evidence linker — fuzzy matching, temporal tracking, silence detection |
| Dev 1 | 4-5 | Citation compiler — evidence-to-citation mapping, no-citation-no-claim validation |
| Dev 2 | 1-3 | Risk scorer — all 6 dimensions, explanation generator, threshold configuration |
| Dev 2 | 4-5 | Integration tests — full pipeline Signal → Commitment → RiskAssessment with citations |

**Deliverable:** `engine.Process(batch)` returning structured output with citations.

### Week 3: Timing + Framer + Full Pipeline

| Owner | Days | Work |
|-------|------|------|
| Dev 1 | 1-2 | Timing engine — cooldown logic, quiet hours, escalation rules |
| Dev 1 | 3-5 | Full `engine.Process()` orchestrator — wires all components, goroutine-based batch processing |
| Dev 2 | 1-2 | Nudge framer — tone templates, relationship-aware generation, citation injection |
| Dev 2 | 3-5 | Examples — CLI, webhook server, Slack bot skeleton |

**Deliverable:** Complete pipeline producing `ProcessOutput` with nudges, brief items, risk alerts. Three working examples.

### Week 4: Testing, Docs, Open Source

| Owner | Days | Work |
|-------|------|------|
| Both | 1-2 | Accuracy benchmarks — precision/recall per component. Target: ≥85% F1 on classifier |
| Both | 3-4 | Documentation — README, architecture, customization, contributing guides |
| Both | 5 | Open source prep — LICENSE, CHANGELOG, GitHub Actions CI, goreleaser for binary releases. Push v0.1.0 |

**Deliverable:** Published `commitment-engine` v0.1.0 on GitHub.

---

## CI/CD

```yaml
# .github/workflows/ci.yml
name: CI
on: [push, pull_request]
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/setup-go@v5
        with:
          go-version: "1.23"
      - run: go test ./...
      - run: go vet ./...
      - run: go build ./...

  release:
    if: startsWith(github.ref, 'refs/tags/')
    uses: goreleaser/goreleaser-action@v6
    # Produces: Linux/Mac/Windows binaries for examples/cli
```

---

## Error Handling Contract

All public functions return `(T, error)` — no panics except in irrecoverable states (e.g., nil required config). Errors are wrapped with context using `fmt.Errorf("classifier: %w", err)` for stack-traceable error chains.

The engine **never silently swallows errors.** Classification failures return a structured error with the signal ID, stage, and underlying cause.
