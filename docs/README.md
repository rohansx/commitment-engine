# commitment-engine: Documentation Index

**Version:** 1.0 — March 2026

---

## Documents

| Document | Description |
|----------|-------------|
| [Product Overview](product-overview.md) | What the engine is, the problem it solves, competitive landscape, quick start |
| [Architecture](architecture.md) | The six-component pipeline, component responsibilities, repo structure, concurrency model |
| [Technical Specification](tech-spec.md) | Language decision (Go), dependencies, structured output, scoring algorithm, testing strategy, build plan |
| [Data Models](data-models.md) | All core types: Signal, Commitment, Evidence, Citation, RiskAssessment, Nudge, ProcessOutput |
| [Risk Scoring](risk-scoring.md) | Six dimensions, scoring algorithm, worked example, why not EVM/ANNs |
| [Hallucination Mitigation](hallucination-mitigation.md) | Four-layer verification: structured output, rule validation, follow-up verification, human confirmation |
| [Nudging System](nudging-system.md) | Behavioral foundations, silence detection, tone templates, anti-spam controls |
| [Theoretical Foundations](theoretical-foundations.md) | Speech Act Theory, Searle's conditions, Goffman framing, behavioral change techniques, references |
| [Open Source Strategy](open-source-strategy.md) | Open core model, what's open vs. commercial, community growth plan, metrics |
| [Roadmap](roadmap.md) | Version-by-version plan: v0.1.0 through v1.0.0 and beyond |
| [Contributing](contributing.md) | How to contribute, development workflow, testing philosophy |

---

## Quick Navigation

**"How does it work?"** → [Architecture](architecture.md)

**"What are the data types?"** → [Data Models](data-models.md)

**"Why Go?"** → [Technical Specification](tech-spec.md#language-decision-why-go)

**"How does it score risk?"** → [Risk Scoring](risk-scoring.md)

**"What about hallucinations?"** → [Hallucination Mitigation](hallucination-mitigation.md)

**"When does it send nudges?"** → [Nudging System](nudging-system.md)

**"When will X be done?"** → [Roadmap](roadmap.md)

**"Why is this open source?"** → [Open Source Strategy](open-source-strategy.md)

**"What's the research basis?"** → [Theoretical Foundations](theoretical-foundations.md)

**"How do I contribute?"** → [Contributing](contributing.md)

---

## Design Principles (Non-Negotiable)

1. **Human-in-the-loop always** — the engine never auto-sends nudges or auto-confirms commitments
2. **Citations, not surveillance** — every claim requires evidence; no unsupported assertions
3. **Score commitments, not people** — no individual reliability scores
4. **Transparent scoring** — every risk factor is named and explainable in plain language
5. **Minimal dependencies** — the core library stays lean and embeddable
6. **MIT license forever** — the core engine stays open source
