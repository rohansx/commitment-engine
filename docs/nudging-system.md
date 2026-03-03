# commitment-engine: Behavioral Nudging System

**Version:** 1.0 — March 2026

---

## Purpose

The nudging system bridges detection and action. Knowing a commitment is at risk is useless without a clear, well-timed, appropriately-framed intervention. The engine generates **draft messages for human approval** — never sends them automatically.

---

## Theoretical Grounding

### Behavior Change Techniques (BCTs)

Behavior change science identifies 93 distinct BCTs (Michie et al., BCT Taxonomy v1). For engineering teams, four are most relevant and implementable:

| BCT | Mechanism | Implementation |
|-----|-----------|----------------|
| **Feedback on behavior** | Show the person what's happening with their commitments | Today Brief showing commitment status changes |
| **Self-monitoring** | Let people see their own patterns | Commitment status visible to the owner themselves |
| **Social proof** | Leverage team norms | "4 of 5 sprint commitments are on track" — never naming individuals |
| **Opt-out defaults** | Reduce friction for action | Pre-drafted messages requiring only "Approve" click |

### Goffman's Frame Analysis

Erving Goffman's work on framing (1974) identifies how the same information can be presented through different interpretive frameworks to produce different responses. Two frames are relevant:

**Natural frame:** Attribute the issue to impersonal forces — the system, the process, the environment.
> "The build pipeline is extending the timeline — should we provision more compute resources?"

**Social frame:** Invoke shared responsibility and team dynamics.
> "Your pending code review is currently blocking three other developers from completing their sprint."

The engine selects frames based on:
- **Risk source:** Technical blocker → natural frame. Activity gap → social frame.
- **Relationship:** Manager-to-report allows more direct framing than peer-to-peer.
- **Escalation level:** First nudge is always the less confrontational frame.

---

## Silence-Based Nudging

This is the key insight: **extended silence is a signal, not just absence of data.**

The engine monitors activity cadence and detects anomalous silence:

- **Normal cadence baseline:** Alex updates JIR-234 every 2-3 days.
- **Anomalous silence detected:** 8 days with no Jira update, no commits to payments-api repo, no standup mention.
- **Triggered response:** Low-pressure check-in: "Hey Alex — checking in on the payments work. Any blockers?"

**Critical distinction:** Silence doesn't always mean delay. The developer may be in a deep work phase producing a large PR. The nudge is framed as an *offer of help*, not an accusation of inaction.

**Configurable silence thresholds.** Some teams update daily; others work in 5-day focused bursts. Operators set the silence threshold per-team or per-person (default: 5 days).

---

## Nudge Generation

### Input to the Framer

```go
type NudgeRequest struct {
    Commitment   Commitment
    Risk         RiskAssessment
    Sender       string       // Who is sending (team lead, CoS AI, etc.)
    Recipient    string       // Who receives
    Relationship string       // "manager", "peer", "cross_team"
    Channel      string       // "slack_dm", "slack_channel", "email"
    PriorNudges  int          // How many times we've nudged about this commitment
    Frame        string       // "natural", "social" — or "" to let framer decide
}
```

### Tone Selection

| Prior Nudges | Relationship | Risk Level | Tone |
|-------------|-------------|------------|------|
| 0 | Any | at_risk | Gentle check-in |
| 0 | Any | overdue | Direct with context |
| 1 | Manager | Any | Direct, request sync |
| 1 | Peer | Any | Still gentle, offer help |
| 2+ | Any | Any | Stakeholder escalation |
| 0 | Cross-team | dependency | Informational alert |
| 0 | Broadcast | Any | Neutral status update |

### Example Outputs by Tone

**Gentle check-in (first nudge, peer, at_risk):**
> Hey Alex — checking in on the payments API v2. Last update I saw was March 8 on JIR-234. Any blockers I can help clear?

**Direct follow-up (second nudge, manager, overdue):**
> Alex — the payments API v2 is due March 15 with 3 subtasks still in To Do. Can we sync for 15 min today to unblock this?

**Dependency alert (cross-team, informational):**
> Rahul — heads up: the payments API v2 is blocked on the auth migration your team owns. Their deadline is March 15, and it's currently unresolved.

**Stakeholder broadcast (timeline changed):**
> Team — the payments API v2 timeline has moved from March 15 to March 22 due to the auth dependency. Updating the sprint plan accordingly.

**Escalation (third nudge, overdue, cascading):**
> [Sender] → [Stakeholder CC] — the payments API v2 is now 5 days overdue and blocking the mobile team's sprint. Need visibility on current status and revised ETA.

---

## Citation Injection

Every nudge draft includes citations for every factual claim. Claims without citations are not made.

```
"Last update I saw was March 8 on JIR-234"
  → Citation: JIR-234, updated March 8, https://jira.example.com/...

"3 subtasks still in To Do"
  → Citation: Jira sprint board, https://jira.example.com/...

"due March 15"
  → Citation: Commitment record, source: Slack message March 1
```

This ensures nudges are defensible. If challenged ("that's not what I said"), the framer can point to the exact source.

---

## Anti-Spam Controls

**Cooldown periods.** Minimum N days between nudges for the same commitment (configurable, default: 3). Even if the commitment becomes critical the next day, the cooldown prevents repeated messages.

**Per-person rate limits.** Maximum N nudges per person per week (configurable, default: 3). Nobody should feel hunted. If a person has multiple at-risk commitments and the rate limit is reached, the engine prioritizes the highest-risk items.

**Quiet hours.** No nudges outside configured working hours (default: 9am-7pm in the team's configured timezone). No weekend nudges by default.

**Escalation ladder enforcement.** The engine never skips levels. Gentle → direct → stakeholder CC, in that order. The only exception is a critical-risk commitment with cascading downstream impact, which can surface at a higher escalation level on first contact.

**Opt-out respected.** If a recipient dismisses a nudge, that commitment enters a longer cooldown (configurable, default: 7 days — double the standard). Repeated dismissals can suppress nudges entirely for a specific commitment (with operator visibility into the dismissal pattern).

---

## Nudge Status Lifecycle

```
drafted → [human reviews]
             │
             ├── approved → [human sends] → sent
             └── dismissed → cooldown extended
```

The engine **never sends messages directly.** It drafts, humans approve and send via their preferred channel (Slack, email, etc.).

The `status` field on `Nudge` tracks this:
- `drafted` — generated, awaiting review
- `approved` — human approved, ready to send
- `sent` — delivered via application layer
- `dismissed` — human dismissed, commitment enters extended cooldown

---

## Today Brief

The Today Brief is a curated daily digest of commitments requiring attention. It is the preferred delivery mechanism for non-critical risks (avoids the urgency framing of a direct message).

Structure:

```
Today's Commitment Brief — March 12, 2026

🔴 Needs attention (2)
  • Payments API v2 — due March 15, no activity in 8 days [View →]
  • Auth migration — 5 days overdue, blocking payments team [View →]

🟡 Monitor (3)
  • Mobile push notifications — due March 20, on track [View →]
  • TRD for billing module — soft deadline end of sprint [View →]
  • Onboarding redesign — dependency on design team, unresolved [View →]

✅ Completed this week (1)
  • API rate limiting — shipped March 10 [View →]
```

Brief items are generated by the `BriefItem` type in `ProcessOutput`. The consuming application (CoS Assistant) renders this in the UI and/or sends it via Slack.

---

## What the System Does NOT Do

**No automatic sending.** Every nudge requires human approval. This is not configurable — it is a fundamental design constraint.

**No personal reliability scores.** The system tracks commitment status, not personal reliability. There is no "Alex has a 60% completion rate" feature. This is intentional and architecturally enforced.

**No surveillance.** The system does not track when developers are online, their response time to messages, or their communication frequency. It only processes signals explicitly provided to the engine (Jira updates, Slack messages in monitored channels, etc.).

**No punitive framing.** Nudge templates are designed to be collaborative and helpful, not accusatory. The framer selects the least confrontational effective frame. If a human editor makes nudges punitive, that's beyond the engine's control — but the default templates are not.
