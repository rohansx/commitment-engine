# commitment-engine: Theoretical Foundations

**Version:** 1.0 — March 2026

This document explains *why* commitment extraction is hard and establishes the theoretical basis for the classification rules the engine implements. This is not academic decoration — it directly informs the code.

---

## Speech Act Theory

When an engineer says "I'll deploy the fix tonight," they aren't describing the world — they're **performing an action** that creates an obligation. J.L. Austin's work (1955, *How To Do Things With Words*) and John Searle's formalization (1969, *Speech Acts*) identified that utterances operate at three levels simultaneously:

| Level | What It Means | How the Engine Uses It |
|-------|--------------|----------------------|
| **Locutionary** | The literal meaning of the words | Raw text processing — date extraction, keyword matching, SVO structure |
| **Illocutionary** | The speaker's intent (promise, question, observation) | Intent classification — is this a commitment or just commentary? |
| **Perlocutionary** | The effect on the listener (team now relies on this) | State change — if classified as commitment, it enters the tracking system |

The engine specifically targets **commissives** — speech acts where the speaker commits themselves to a future action.

### The Five Illocutionary Act Types

| Type | Description | Example | Engine Treatment |
|------|-------------|---------|-----------------|
| **Commissives** | Speaker commits to future action | "I'll ship the API by Friday" | **Track this** |
| **Representatives** | Assertions of fact | "The server is down" | Ignore (not a commitment) |
| **Directives** | Commands or requests | "Can you restart the pod?" | Ignore (not a commissive) |
| **Expressives** | Emotional statements | "I'm frustrated with this codebase" | Ignore (not actionable) |
| **Declarations** | Immediate state changes | "This feature is now deprecated" | Ignore (past/immediate, not future) |

**Only commissives become tracked commitments.**

---

## Searle's Conditions for a Valid Promise

Searle defined six conditions that must be satisfied for an utterance to constitute a genuine promise. These translate directly into classification heuristics:

| Condition | What It Requires | Classification Implication |
|-----------|-----------------|--------------------------|
| **Propositional content** | Predicates a future act of the speaker | Must reference speaker's own future action |
| **Preparatory 1** | The hearer would prefer the act to non-performance | The promise must be wanted (distinguishes from threats) |
| **Preparatory 2** | Not obvious the speaker would do it anyway | Commitment must be non-trivial |
| **Sincerity** | The speaker intends to do the act | Sarcasm detection, tone analysis |
| **Essential** | The speaker obligates themselves to the act | Must be a genuine obligation, not a speculation |
| **Mutual understanding** | Both parties understand the illocutionary force | Not a private thought, a communicated commitment |

### Practical Classification Challenge

Without these criteria, the engine generates false positives from:

| Pattern | Example | Why It Fails |
|---------|---------|-------------|
| **Sarcasm** | "Sure, I'll just rewrite the entire codebase by tomorrow 🙄" | Fails sincerity condition — speaker doesn't intend to do it |
| **Hedging** | "I'll try to get to it if I have time" | Fails essential condition — no genuine obligation created |
| **Directives** | "Can we get this done by Friday?" | Fails propositional content — predicates hearer's action, not speaker's |
| **Past tense** | "I shipped that fix yesterday" | Fails propositional content — past act, not future |
| **Conditional** | "If the API is stable, we could launch next week" | Fails essential condition — contingent on uncertain future state |
| **Speculation** | "I think we might have it done by end of month" | Fails essential condition — no obligation created |
| **Aspirational** | "We should probably look at the caching layer" | Fails propositional content — vague, no timeline, no commitment |

The classifier must distinguish these cases reliably. Speech act theory provides the **rules**; the hybrid rule-based + LLM approach provides the **implementation**.

---

## Temporal Reference in Commitment Language

Linguistic research on temporal reference (Reichenbach, 1947; Klein, 1994) identifies three points in time that every utterance implicitly encodes:

- **Speech time (S):** When the utterance is produced ("now")
- **Reference time (R):** The time frame the utterance is about
- **Event time (E):** When the described event actually occurs

For commitments, we care about:

| Signal | Meaning | Example |
|--------|---------|---------|
| E after S | Future commitment | "I'll ship it by Friday" — ship event is after speech time |
| E at S | Immediate statement | "I'm deploying now" — informational, not a tracked commitment |
| E before S | Historical fact | "I shipped that yesterday" — past, not a commitment |
| R is vague | Soft or rejected | "We'll get to it eventually" — no specific reference time |

The date extractor in the classifier specifically looks for temporal expressions where the event time is clearly after the speech time. Ambiguous cases (e.g., "we're planning to ship this" with no deadline) are classified as soft commitments with low confidence.

---

## Goffman's Frame Analysis

Erving Goffman's *Frame Analysis* (1974) examines how humans use interpretive frameworks to make sense of situations. For the nudging system, two frames are directly applicable:

**Natural frame:** Events are caused by impersonal natural forces (systems, processes, environment).
> "The build pipeline is extending the timeline due to resource contention."

**Social frame:** Events are caused by human agents and subject to social norms.
> "Your pending code review is blocking three other developers from completing their sprint."

The nudge framer selects between these based on:

1. **Risk source:** If the primary risk factor is technical (build failures, infrastructure issues), natural frame. If the primary risk factor is human activity gap (silence, no updates), social frame.

2. **Escalation level:** Natural frames are less confrontational and preferred for first nudges. Social frames invoke shared responsibility and are appropriate for follow-up nudges.

3. **Cultural context:** Some team cultures respond better to one frame than the other. Future versions may allow per-team frame preference configuration.

The choice of frame is not just politeness — research on compliance and behavioral change shows that blaming impersonal forces ("the system caused this") preserves face for the recipient and increases cooperation rates compared to attributing cause to the person's behavior.

---

## Behavioral Change Techniques

The BCT Taxonomy v1 (Michie et al., 2013) catalogues 93 behavior change techniques across 16 clusters. For engineering team commitment tracking, four are most applicable and implementable:

### 1. Feedback on Behavior (BCT 2.2)

Provide information about the person's behavior in terms of the behavior (not just the outcome).

*Implementation:* Today Brief shows commitment status changes — not just "at risk" but "your payments API commitment hasn't had a Jira update in 8 days, deadline is March 15." The person sees their behavior pattern, not just a risk score.

*Evidence:* Meta-analysis (Ivers et al., 2012, Cochrane Review) shows feedback interventions have moderate-to-large effects on professional behavior change.

### 2. Self-Monitoring (BCT 2.4)

Establish a method for the person to monitor and record their own behavior.

*Implementation:* Commitment owners can see the full history of their tracked commitments — what they committed to, when they updated, what the current status is. This is available without a manager's intervention.

*Evidence:* Strong evidence base for self-monitoring increasing compliance across domains (Burke et al., 2011, systematic review).

### 3. Social Proof (BCT 6.2)

Provide information about what most people in a comparable group do.

*Implementation:* Brief includes team-level (never individual) statistics: "4 of 5 sprint commitments are on track this week." This creates implicit social pressure to maintain team norms without naming individuals.

*Note:* Never used punitively ("Alex is the only one behind") — aggregate statistics only.

### 4. Prompts/Cues (BCT 7.1)

Introduce a stimulus designed to prompt or cue the behavior.

*Implementation:* The nudge draft is the prompt. Pre-drafted messages requiring only "Approve" click reduce friction to the point where the human default is to approve, not to skip. The opt-out default design means inaction = action.

---

## The Commitment Lifecycle (From Organizational Psychology)

Research on organizational commitment (Meyer & Allen, 1991; Gollwitzer, 1999) identifies that commitment strength correlates with:

1. **Specificity:** Vague commitments ("I'll look into it") are weaker than specific ones ("I'll have the fix deployed by Thursday 5pm")
2. **Public declaration:** Commitments made in front of witnesses (e.g., in a team Slack channel) are stronger than private ones
3. **Implementation intention:** When the committer has a clear plan for execution, the commitment is more likely to be honored
4. **Temporal proximity:** Commitments with near-term deadlines are honored at higher rates than far-future ones — until they become so urgent that they trigger anxiety rather than action

These principles inform the classifier's confidence scoring:

- Specific deadline + public channel + named owner → high confidence hard commitment
- Vague timeline + no deadline + no witness → low confidence, soft at best
- Implementation mentioned ("I'll start this morning after standup") → slight confidence boost

They also inform the timing engine's nudge strategy: the optimal intervention point is when the commitment is specific enough to be actionable but not yet so overdue that the recipient is avoidant.

---

## References

Austin, J.L. (1955/1962). *How To Do Things With Words*. Oxford University Press.

Burke, L.E., Wang, J., Sevick, M.A. (2011). Self-monitoring in weight loss: A systematic review of the literature. *Journal of the American Dietetic Association*, 111(1), 92-102.

Dhuliawala, S., Komeili, M., Xu, J., Raileanu, R., Li, X., Celikyilmaz, A., Weston, J. (2024). Chain-of-Verification Reduces Hallucination in Large Language Models. *Findings of ACL 2024*.

Goffman, E. (1974). *Frame Analysis: An Essay on the Organization of Experience*. Harper & Row.

Gollwitzer, P.M. (1999). Implementation intentions: Strong effects of simple plans. *American Psychologist*, 54(7), 493-503.

Ivers, N., Jamtvedt, G., Flottorp, S., Young, J.M., Odgaard-Jensen, J., French, S.D., O'Brien, M.A., Johansen, M., Grimshaw, J., Oxman, A.D. (2012). Audit and feedback: effects on professional practice and healthcare outcomes. *Cochrane Database of Systematic Reviews*.

Klein, W. (1994). *Time in Language*. Routledge.

Meyer, J.P., Allen, N.J. (1991). A three-component conceptualization of organizational commitment. *Human Resource Management Review*, 1(1), 61-89.

Michie, S., Richardson, M., Johnston, M., et al. (2013). The behavior change technique taxonomy (v1) of 93 hierarchically clustered techniques: building an international consensus for the reporting of behavior change interventions. *Annals of Behavioral Medicine*, 46(1), 81-95.

Polak, P., Morgan, B. (2024). ChatExtract: Structured Information Extraction in Scientific Text Documents Through Human-Machine Dialogues. *Nature Communications* (preprint/published reference from spec).

Reichenbach, H. (1947). *Elements of Symbolic Logic*. Free Press.

Searle, J.R. (1969). *Speech Acts: An Essay in the Philosophy of Language*. Cambridge University Press.
