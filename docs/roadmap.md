# commitment-engine: Roadmap

**Version:** 1.0 — March 2026

---

## Version Overview

| Version | Timeline | Status | Theme |
|---------|----------|--------|-------|
| v0.1.0 | Weeks 1-4 | In Progress | MVP: Core pipeline working |
| v0.2.0 | Weeks 5-6 | Planned | Timing + Framer + Examples |
| v0.3.0 | Weeks 7-8 | Planned | Local LLM + Plugin system |
| v0.4.0 | Weeks 9-10 | Planned | Pattern learning + Multi-language |
| v1.0.0 | Week 12 | Planned | Production-ready + CoS commercial launch |

---

## v0.1.0 — MVP (Weeks 1-4)

**Theme:** The judgment pipeline working end-to-end.

### Included

- **All six component interfaces defined** — pluggable, independently testable
- **Commitment Classifier** — hybrid rule-based + LLM approach
  - Rule engine: date extraction, keyword triggers, negation, sarcasm detection
  - LLM path: Anthropic Claude structured output, instructor-go enforcement
  - Follow-up verification for medium-confidence results
  - 200+ test patterns (hard, soft, dependency, deadline_change, rejected)
- **Evidence Linker** — multi-signal correlation
  - Exact matching (Jira keys, @mentions)
  - Fuzzy name matching (Levenshtein)
  - Temporal proximity scoring
  - Silence detection
- **Risk Scorer** — multi-dimensional (5 of 6 dimensions, Pattern dimension in v0.3+)
  - Temporal, staleness, dependency, conflict, cascading
  - Compound risk detection
  - Plain-language explanation generator
  - Full citation integration
- **Citation Compiler** — no-citation-no-claim enforcement
- **LLM Provider abstraction** — Anthropic (default), OpenAI (fallback), Mock (testing)
- **`engine.Process(batch)`** — full orchestration with goroutine-based parallel classification
- **All core data models** — Signal, Commitment, Evidence, Citation, RiskAssessment, ProcessOutput
- **GitHub Actions CI** — test + build on every push
- **Documentation** — README, architecture, tech-spec, data-models, risk-scoring, contributing

### NOT included in v0.1.0

- Timing engine (v0.2.0)
- Nudge framer (v0.2.0)
- Working examples beyond basic/ (v0.2.0)
- Local LLM support (v0.3.0)
- Pattern-based risk scoring (v0.3.0)

### Success Criteria

- `go test ./...` passes with 200+ test cases
- Classifier precision ≥85%, recall ≥80% on test dataset
- `engine.Process()` handles 100 signals in <2 seconds (with mock provider)
- Published to GitHub with MIT license

---

## v0.2.0 — Timing + Framer + Examples (Weeks 5-6)

**Theme:** The engine can now act, not just detect.

### Included

- **Timing Engine** — complete timing decision logic
  - Cooldown period enforcement
  - Quiet hours (timezone-aware)
  - Per-person rate limiting
  - Escalation ladder (gentle → direct → stakeholder)
  - Surface priority: now / today_brief / this_week / wait
- **Nudge Framer** — context-aware draft generation
  - Tone templates: check_in, direct, dependency_alert, escalation, update
  - Relationship-aware framing (peer, manager, cross-team, broadcast)
  - Natural vs. social frame selection
  - Citation injection in all drafts
  - Goffman framing theory implementation
- **Working Examples**
  - `examples/basic/` — classify a single message
  - `examples/cli/` — pipe a JSON export → structured commitments
  - `examples/webhook/` — HTTP webhook: receive signal → return assessment
  - `examples/slack-bot/` — Slack bot skeleton using the engine
  - `examples/full-pipeline/` — ingest → classify → score → time → frame → output
- **BriefItem generation** — structured daily/weekly digest items
- **goreleaser** — binary releases for the CLI example

### Success Criteria

- All five examples compile and run with `go run ./examples/<name>/`
- Timing cooldown tests pass with mock clock
- Nudge framer generates appropriate tone for each relationship/risk combination
- v0.2.0 released on GitHub

---

## v0.3.0 — Local LLM + Plugin System (Weeks 7-8)

**Theme:** Flexibility and self-sufficiency for power users.

### Included

- **Ollama provider** — local model support via OpenAI-compatible endpoint
  - Zero API cost for self-hosted deployments
  - Tested with Llama 3.1 8B, Llama 3.1 70B, Mistral 7B
  - Configuration: `LLMProvider: "ollama"`, `LLMEndpoint: "http://localhost:11434"`
  - Benchmarks: accuracy comparison vs. Claude Sonnet (expected: 15-20% lower F1)
- **Plugin interface for custom scorers**
  ```go
  type ScorerPlugin interface {
      Name() string
      Score(c Commitment, evidence []Evidence) (score int, factors []string, err error)
  }
  ```
  Allows teams to add domain-specific risk dimensions (e.g., regulatory deadline risk, customer commitment risk)
- **Plugin interface for custom classifiers**
  - Teams can supply their own classification logic without modifying engine internals
- **Improved entity resolution**
  - Embedding-based name matching (replace Levenshtein with semantic similarity)
  - Topic clustering for improved evidence linking
  - Configurable similarity thresholds
- **Pattern-based risk dimension** (the 6th dimension)
  - Requires historical outcome data from at least 30 prior commitments
  - Automatically skipped if insufficient data

### Success Criteria

- Local LLM (Ollama) produces valid output for all 200+ test cases
- Plugin interface allows adding a custom scorer in <20 lines of code
- Pattern dimension activates correctly when sufficient data is available

---

## v0.4.0 — Pattern Learning + Multi-Language (Weeks 9-10)

**Theme:** The engine gets smarter with use.

### Included

- **Pattern learning from outcomes**
  - Tracks commitment outcomes (completed on time, slipped, cancelled)
  - Identifies risk patterns: "auth-related commitments slip 40% of the time in Q1"
  - Applies learned patterns to the risk scorer (Pattern dimension fully implemented)
  - Privacy-preserving: patterns are aggregated over commitment categories, not individuals
- **Multi-language signal support**
  - Spanish, French, German, Portuguese (Brazilian)
  - Language detection → language-specific prompt variant
  - Benchmark: F1 within 10% of English baseline for supported languages
- **Commitment deduplication**
  - Detect when two signals describe the same commitment
  - Merge duplicate detections before they enter the review queue
- **Retrospective analysis API**
  - Given a time range, analyze how commitment tracking performed
  - Metrics: detection rate, confirmation rate, on-time completion rate, average slip days
- **Streaming support**
  - `engine.ProcessStream()` for real-time signal processing (instead of batch)
  - Useful for Slack webhook integrations that receive messages one at a time

### Success Criteria

- Pattern learning activates after 30+ labeled outcomes
- Multi-language F1 ≥75% for all supported languages
- Deduplication reduces review queue false duplicates by ≥80%

---

## v1.0.0 — Production Ready (Week 12)

**Theme:** Stable API, published benchmarks, commercial CoS Assistant launch.

### Included

- **API stability guarantee** — no breaking changes to public interfaces without major version bump
- **Published accuracy benchmarks**
  - Full benchmark suite against labeled test data
  - Comparison: commitment-engine vs. naive LLM extraction (no framework)
  - Published in `/docs/benchmarks.md` with methodology and dataset description
- **Performance benchmarks**
  - Classification throughput: signals per second per goroutine
  - Memory profile: heap allocation under sustained load
  - LLM call overhead: latency distribution (p50, p95, p99)
- **Security review**
  - Dependency audit (no known CVEs)
  - Input sanitization review (prompt injection prevention)
  - PII handling review
- **Semantic versioning commitment** — SemVer strictly followed from v1.0.0 forward
- **Migration guides** — v0.x → v1.0.0 migration documentation
- **1,000 GitHub stars target**

### CoS Assistant Commercial Launch (concurrent)

v1.0.0 of the engine aligns with the commercial launch of CoS Assistant:
- Managed hosted deployment
- Slack/Jira/Linear connectors
- Web UI: Commitment Board, Today Brief, Action Queue
- Team onboarding and consent management
- Pricing: per-seat SaaS subscription

---

## Post-1.0 Roadmap (Backlog)

These features are not committed to a specific version but are on the horizon:

| Feature | Rationale |
|---------|-----------|
| **Fine-tuned classifier** | Once we have 1,000+ labeled commitment examples, fine-tuning a small model for commitment detection will improve F1 and reduce API costs |
| **Embedding-based semantic similarity** | Replace fuzzy string matching with vector similarity for evidence linking — improves accuracy for paraphrased commitments |
| **Linear + Notion connectors** (in CoS) | Extend connector coverage beyond Slack/Jira |
| **Commitment graph visualization** | Dependency graph showing cascading commitment chains |
| **Team health metrics** | Aggregated (not individual) commitment completion rates, slip frequency, dependency density |
| **Calendar integration** | Link commitments to calendar events for deadline reminders |
| **Webhook event system** | Push events to external systems when commitment status changes |
| **Go WASM build target** | Allow embedding in browser-side tools |
| **Rust hot path option** | For CPU-bound embedding computation, optional Rust subprocess |

---

## Version History

| Version | Date | Notes |
|---------|------|-------|
| v0.1.0 | March 2026 | Initial release |
| v0.2.0 | April 2026 | Planned |
| v0.3.0 | April 2026 | Planned |
| v0.4.0 | May 2026 | Planned |
| v1.0.0 | May 2026 | Planned — CoS commercial launch |

---

## What Won't Change

These design decisions are locked:

1. **Human-in-the-loop** — the engine never auto-sends nudges or auto-confirms commitments. This is non-negotiable.
2. **Citation-first** — every claim requires evidence. No unsupported assertions.
3. **No personal reliability scores** — the engine tracks commitments, not people.
4. **MIT license** — the core engine stays open source.
5. **Go for the core** — no language migration planned.
6. **No storage opinion** — the engine remains storage-agnostic.
