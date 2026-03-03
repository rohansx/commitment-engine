# commitment-engine: Open Source & Commercial Strategy

**Version:** 1.0 — March 2026

---

## The Open Core Model

```
┌──────────────────────────────────────────────────────────┐
│  CoS Assistant (Commercial Product — Proprietary)         │
│                                                           │
│  • Web UI: Commitment Board, Today Brief, Action Queue    │
│  • Slack/Jira/Linear/GitHub connectors with OAuth         │
│  • Team consent & sharing controls                        │
│  • Audit logging & compliance (SOC 2 Type II)             │
│  • Team management & SSO (SAML/OIDC)                      │
│  • Hosted deployment, SLAs, support                       │
│  • Analytics: team commitment health trends               │
│                                                           │
│  ┌──────────────────────────────────────────────────────┐ │
│  │  commitment-engine (Open Source — MIT License)        │ │
│  │                                                       │ │
│  │  • Commitment classifier                             │ │
│  │  • Evidence linker                                   │ │
│  │  • Risk scorer                                       │ │
│  │  • Timing engine                                     │ │
│  │  • Nudge framer                                      │ │
│  │  • Citation compiler                                 │ │
│  │  • LLM provider abstraction                          │ │
│  │  • All data models                                   │ │
│  └──────────────────────────────────────────────────────┘ │
└──────────────────────────────────────────────────────────┘
```

---

## Why Open Source the Core?

### 1. Credibility

"Our judgment engine is open source — read the code, run the tests, verify the benchmarks."

Trust is the primary product for a system that handles sensitive team commitments. An open, auditable engine is more trustworthy than a black box. Users who are skeptical of AI judgment can inspect exactly how classifications are made and submit improvements.

### 2. Distribution

Every developer who imports the library is a potential CoS Assistant customer, contributor, or evangelist. Go's `go get github.com/cosassistant/commitment-engine` is frictionless — no sign-up, no sales conversation, no demo request. Engineers discover the library, build with it, and become familiar with the model before encountering the commercial product.

### 3. Defensibility

If competitors copy the approach, they are:
- Validating our framework as the standard
- Contributing to adoption of our data model and API conventions
- Potentially contributing back improvements

Open-sourcing before copying protects the original innovation better than trade secrecy.

### 4. Recruitment

Open source projects attract engineering talent. A contributor who has already worked on the engine is a more effective hire than a stranger. Public contributions become portfolio items that accelerate recruiting.

### 5. Precedent

Every major developer-focused infrastructure company has validated this model:

| Open Source | Commercial | Outcome |
|-------------|-----------|---------|
| Elasticsearch | Elastic Cloud | $5B+ valuation |
| Grafana | Grafana Cloud | $6B valuation |
| Terraform | Terraform Cloud | Acquired by IBM for $6.9B |
| PostHog | PostHog Cloud | $224M Series C |
| Temporal | Temporal Cloud | $323M Series B |
| Supabase | Supabase Cloud | $200M Series C |

The pattern is consistent: open-source the infrastructure layer, sell the managed version.

---

## What's Open Source

Everything in this repository: the full judgment engine, all six components, all data models, all examples, all tests.

**The engine is NOT open source as a compliance checkbox.** It's genuinely open:
- Full test suite with 200+ patterns
- Benchmarking against published accuracy targets
- Prompt templates (our core IP) — because prompt transparency builds trust
- Architecture decisions documented in `/docs`

This is opinionated: we believe the classification logic being open makes the commercial product more trustworthy, not less defensible. The moat is in the connectors, the UI, the managed infrastructure, and the accumulation of team-specific data — not in the classification algorithm.

---

## What's Commercial

| Feature | Rationale |
|---------|-----------|
| Slack/Jira/Linear/GitHub OAuth connectors | Integration work with commercial partner programs and security review; changes frequently |
| Web UI (Commitment Board, Today Brief) | Designed specifically for CoS Assistant's UX, not general-purpose |
| Hosted deployment with SLAs | Infrastructure, support, and reliability guarantees |
| Audit logging & compliance | Enterprise requirements (SOC 2, GDPR data residency) |
| SSO / SAML / OIDC | Enterprise identity integration |
| Team management (multi-workspace, roles) | Multi-tenant infrastructure |
| Analytics & trend reports | Requires persistent, aggregated team data |

---

## License

**MIT License.** The most permissive standard license. Chosen because:

- Maximum adoption: corporations can embed MIT code without legal review in most organizations
- No copyleft risk: downstream users don't need to open-source their applications
- No "open core trap": we're not using AGPL as a moat (which would undermine the credibility argument)

The commercial product does not require a commercial license for use of the library. This is intentional.

---

## Who Will Use the Library

**Internal tooling builders:** DevOps engineers at mid-to-large companies who already have Slack/Jira and want commitment tracking without buying another SaaS product. They'll embed the engine in their existing internal tools.

**AI agent builders:** Teams using LangGraph, CrewAI, or custom agent frameworks who need commitment detection as a capability. The engine provides the judgment layer; their agent provides the orchestration.

**Consulting firms:** Technical consultants building project visibility dashboards for clients. The library provides the core logic; they build the client-specific UI on top.

**Product teams at project management companies:** The model of signal-to-commitment extraction is valuable for any project management tool. Companies building alternatives to Jira or Linear may embed the engine's classification logic.

**Academics:** Researchers studying organizational commitments, communication patterns, and team dynamics. The engine provides a reproducible, citable tool for extracting commitment data from real-world communications.

---

## Community Growth Plan

### Phase 1: Launch (v0.1.0, Week 4)

- Publish to GitHub with MIT license
- README designed to convert visitors to users in under 5 minutes
- GitHub Actions CI with badge showing test results and accuracy benchmarks
- goreleaser for binary releases (CLI example)
- Post on Hacker News "Show HN", relevant subreddits (r/golang, r/devops), and developer communities

### Phase 2: Ecosystem (v0.2.0-v0.3.0, Weeks 5-10)

- Publish examples for all major integration patterns (Slack bot, webhook, CLI)
- Accept and merge community contributions
- Write blog posts on architecture decisions (Go for LLM orchestration, citation-first design, behavioral nudging theory)
- Conference talks: GopherCon, KubeCon (DevOps track)

### Phase 3: Standards (v1.0.0, Week 12)

- Publish accuracy benchmarks comparing commitment-engine to naive LLM extraction
- Engage with team productivity / engineering effectiveness research community
- Position the data model (Signal, Commitment, Evidence, Citation) as a proposed standard for commitment tracking interoperability

---

## Metrics for Open Source Success

| Metric | 4-week target | 12-week target |
|--------|--------------|----------------|
| GitHub stars | 100 | 1,000 |
| Total `go get` downloads | 200 | 2,000 |
| External contributors | 0 | 5 |
| Open issues | — | 20+ |
| Example forks | 5 | 50 |
| CoS Assistant signups from library users | 5 | 50 |

---

## Relationship to CoS Assistant Revenue

The library drives commercial growth through four mechanisms:

1. **Top-of-funnel:** Developers who use the library discover CoS Assistant as the managed version
2. **Trust building:** Open source engine makes enterprise buyers comfortable with the commercial product
3. **Competitive positioning:** Establishes the standard before competitors can copy it
4. **Partner enablement:** System integrators and consulting firms build on the library, then recommend CoS Assistant to clients who want managed hosting

The library is not itself monetized. There is no "commercial license required for production use." This is a deliberate choice that prioritizes adoption over short-term revenue from the open source project.
