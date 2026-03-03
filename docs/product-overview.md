# commitment-engine: Product Overview

**Version:** 1.0 — March 2026
**Status:** Final Draft for Implementation
**Repository:** `github.com/cosassistant/commitment-engine`
**License:** MIT (open core — commercial product CoS Assistant built on top)

---

## What Is This?

**commitment-engine** is a standalone, embeddable Go library that transforms unstructured team signals — Slack messages, Jira ticket updates, meeting transcripts, Git commits — into structured, risk-scored, actionable commitments with full citation trails.

It is the **judgment engine**: the missing intelligence layer that no existing tool provides.

- Slack search finds messages.
- Jira shows ticket status.
- Fireflies transcribes meetings.
- Bond AI shows a dashboard.

**Nobody connects the dots, weighs the signals, decides the right timing, and frames the output with citations.**

commitment-engine does exactly that.

---

## The Four Questions Only This Engine Answers (Together)

### 1. "Is this a real commitment?"
Classifies natural language against rigorous linguistic criteria — handling sarcasm, hedging, and ambiguity — so only genuine promises enter the tracking system.

### 2. "Is it at risk, and why?"
Multi-dimensional risk scoring with plain-language explanations and evidence correlation. Not just a number — a reason.

### 3. "When and how should we nudge?"
Timing intelligence that avoids alert fatigue while catching slippage early enough to act. Respects cooldowns, quiet hours, and escalation ladders.

### 4. "What exact evidence backs every claim?"
Every output grounded in source links. If no evidence exists, no claim is made. Citations, not surveillance.

---

## The Problem in Plain Language

In every engineering organization, critical commitments live in the space between conversations and tracking systems.

A VP says "We'll ship the payments API by March 15" in a Slack thread. No Jira ticket is created. No reminder is set. Three weeks later, the deadline passes and nobody noticed until the downstream mobile team asks why they're blocked.

This isn't rare. **It's the default.**

Research on engineering team communication reveals that **verbal commitments decay silently** because:

- Slack generates hundreds of messages per channel per day — commitments drown in noise.
- Jira only tracks what humans manually enter — the gap between conversation and ticket is where promises die.
- Meeting transcripts get filed but never parsed for actionable commitments.
- Status meetings exist primarily to manually reconstruct what everyone already said they'd do.

**The cost is measurable:** A 5-person engineering leadership pod at $150/hour spends approximately 10+ hours per week chasing status updates. That's **$390,000/year in coordination overhead** that produces no product value.

---

## What It Is vs. What It Is Not

### What It Is
- A **Go library** importable with `go get` — embeddable in 5 lines of code
- A **judgment pipeline** that makes decisions about what matters and why
- A **citation engine** that traces every claim to source evidence
- **Human-in-the-loop only** — it suggests actions, never auto-executes

### What It Is NOT
- Not a UI, dashboard, or chat interface (that's CoS Assistant)
- Not a Slack/Jira connector (those live in the application layer)
- Not an LLM training framework — it uses external providers (Anthropic, OpenAI, local models)
- Not a replacement for Jira or Slack — it augments them with judgment

---

## The Pipeline at a Glance

```
Signal Input → Classifier → Linker → Scorer → Timer → Framer → Cited Output
```

**Input:** Raw signals — a Slack message, a Jira comment, a transcript segment, a Git commit message.

**Output:** Structured commitment objects with risk assessments, timing recommendations, nudge drafts, and citation chains — all JSON-serializable for storage or API use.

---

## Five-Minute Quick Start

```go
package main

import (
    "fmt"
    "os"
    "time"

    engine "github.com/cosassistant/commitment-engine"
)

func main() {
    e := engine.New(engine.Config{
        LLMProvider: "anthropic",
        LLMKey:      os.Getenv("ANTHROPIC_API_KEY"),
    })

    out, err := e.Process(engine.Batch{
        Signals: []engine.Signal{
            {
                Source:    "slack",
                Author:    "alex",
                Content:   "I'll ship the payments API by March 15",
                Timestamp: time.Now(),
                URL:       "https://slack.com/archives/C0123/p1234567890",
            },
        },
    })
    if err != nil {
        panic(err)
    }

    for _, c := range out.NewCommitments {
        fmt.Printf("Commitment: %s\n", c.Statement)
        fmt.Printf("Owner: %s, Deadline: %s\n", c.Owner, c.Deadline)
        fmt.Printf("Confidence: %.0f%%\n", c.Confidence*100)
    }

    for _, nudge := range out.SuggestedNudges {
        fmt.Printf("\nSuggested nudge:\n%s\n", nudge.Draft)
        fmt.Printf("Rationale: %s\n", nudge.Rationale)
    }
}
```

---

## Competitive Landscape

| Tool | What It Does | What's Missing |
|------|-------------|---------------|
| Slack | Messaging + search | No commitment extraction, no tracking |
| Jira | Ticket tracking | Only tracks what humans manually enter |
| Fireflies / Otter | Meeting transcription | Transcribes but doesn't parse commitments |
| Bond AI | Leadership dashboard | Aggregates but doesn't classify or score |
| Linear | Project management | Modern Jira — same gap: manual entry only |
| GitHub Copilot | Code assistance | Completely different domain |

**No open-source library exists** that combines commitment classification + multi-source evidence linking + multi-dimensional risk scoring + timing logic + citation-grounded framing in one reusable package.

---

## Who Builds With This Library

- DevOps teams building internal Slack bots for commitment tracking
- Product managers building custom project tracking dashboards
- AI agent builders (LangGraph/CrewAI users) needing commitment detection as a capability
- Consulting firms building client-facing project dashboards
- Enterprise teams embedding commitment tracking into existing internal tools
- Academics studying organizational commitment patterns

---

## Commercial Context: Open Core Model

```
┌──────────────────────────────────────────────────────────┐
│  CoS Assistant (Commercial Product — Proprietary)         │
│  • Web UI, Slack/Jira/Linear connectors with OAuth        │
│  • Team consent & sharing controls                        │
│  • Hosted deployment, audit logging, SSO                  │
│                                                           │
│  ┌──────────────────────────────────────────────────────┐ │
│  │  commitment-engine (Open Source — MIT License)        │ │
│  │  • All six pipeline components                        │ │
│  │  • Full judgment logic, open and auditable            │ │
│  └──────────────────────────────────────────────────────┘ │
└──────────────────────────────────────────────────────────┘
```

The core judgment engine is MIT-licensed and open source. CoS Assistant is the commercial product built on top, adding connectors, UI, and hosted infrastructure.

This mirrors proven open-core successes: Elasticsearch → Elastic Cloud, Grafana → Grafana Cloud, Terraform → Terraform Cloud.

---

## Ethical Design Principles

**"Score commitments, not people."**

The engine has no concept of individual reliability scores. It tracks whether a specific commitment is on track — not whether a specific person is reliable. There are no personal performance databases, no "reliability ratings," no historical employee scoring.

**"Citations, not surveillance."**

Every claim the engine makes links to source evidence. If no evidence exists, no claim is made. The output is a transparent, auditable trail — not opaque AI judgment.

**Human-in-the-loop always.** No commitment is confirmed, no nudge is sent, without human approval.
