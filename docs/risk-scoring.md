# commitment-engine: Risk Scoring

**Version:** 1.0 — March 2026

---

## Overview

The risk scorer produces a **0-100 score** with a **plain-language explanation** for every tracked commitment. The score is multi-dimensional, transparent, and auditable — every point maps to a named factor.

The design goal is a VP-level explanation in 30 seconds: *"This commitment is at risk because the deadline is in 3 days, there's been no activity in 8 days, and the auth dependency is unresolved."* No neural network needed.

---

## Why Rule-Based Scoring (Not Neural Networks or EVM)

### Why Not Earned Value Management?

Earned Value Management (SPI = EV/PV, where EV = earned value, PV = planned value) is a sound project management methodology. But it requires data that doesn't exist for verbal commitments:

- **Planned Value (PV)** requires estimated hours for the task — verbal commitments in Slack don't have hour estimates
- **Earned Value (EV)** requires percent-complete measurement — there's no quantified progress metric for "I'll fix the auth issue"
- **SPI works for formal project plans with WBS and resource allocation** — not informal engineering promises

### Why Not Neural Networks?

ANNs could theoretically learn non-linear risk patterns. But:

1. **Cold start:** Zero labeled training data on day one. An ANN trained on nothing is random noise.
2. **Interpretability requirement:** The score must be explainable, not just accurate.
3. **Debuggability:** When a rule-based scorer produces a wrong assessment, you adjust specific thresholds. With an ANN, you retrain on corrected data.

Neural networks for pattern detection ("commitments in this codebase tend to slip") are a v0.3+ feature once real usage data exists.

### Why Not CVSS?

CVSS (probability × impact) is conceptually applicable, but the specific security vulnerability metrics (attack vector, privileges required, scope) don't transfer to commitment tracking. We take the conceptual structure (severity levels, multiple dimensions) without the security-specific metrics.

---

## The Six Risk Dimensions

| Dimension | What It Measures | Max Score | Source |
|-----------|-----------------|-----------|--------|
| **Temporal** | Time remaining vs. deadline proximity | 25 | Commitment deadline field |
| **Staleness** | Days since last evidence of activity | 20 | Evidence timestamps |
| **Dependency** | Unresolved blockers | 15 per dep | Linked commitment statuses |
| **Pattern** | Historical reliability of similar commitments | 15 | Past commitment outcomes |
| **Conflict** | Contradictory signals | 15 | Evidence sentiment analysis |
| **Cascading** | Downstream commitments blocked by this one | 10 | Dependency graph |

**Total possible: 100 (capped).**

---

## Dimension Details

### Temporal Dimension (0-25 points)

| Condition | Points | Factor Text |
|-----------|--------|-------------|
| Overdue (deadline passed) | 25 | "Overdue by N days" |
| ≤3 days to deadline | 15 | "N days to deadline" |
| ≤7 days to deadline | 8 | "Deadline in N days" |
| >7 days to deadline | 0 | — |

**Compound multiplier:** If deadline ≤3 days AND last activity >5 days ago, add 15 bonus points. These two conditions together indicate a critical situation beyond what each dimension would score alone.

### Staleness Dimension (0-20 points)

Activity signals include: Jira ticket updates, commits to related repos, Slack mentions of the commitment topic, standup mentions.

| Days Since Last Activity | Points | Factor Text |
|--------------------------|--------|-------------|
| >10 days | 20 | "No activity in N days" |
| 6-10 days | 12 | "Last update N days ago" |
| 3-5 days | 5 | "Limited activity recently" |
| <3 days | 0 | — |

**Silence threshold is configurable.** Some teams work in long focused bursts; others update constantly. Default: 5 days triggers the first staleness signal.

### Dependency Dimension (0-15 per unresolved dependency)

Each unresolved blocker adds 10 points (up to a practical cap based on commitment score max of 100).

| Condition | Points |
|-----------|--------|
| N unresolved dependencies | N × 10 |
| All dependencies resolved | 0 |

A dependency is "unresolved" when:
- The blocking commitment's status is `detected`, `confirmed`, `at_risk`, or `overdue`
- The blocking commitment is past its own deadline

### Pattern Dimension (0-15 points)

*MVP: Not implemented. Returns 0 until v0.3+.*

For v0.3+, this dimension will analyze historical commitment patterns from the same team, owner, or codebase area. If similar commitments from this owner have historically slipped by X%, apply proportional risk.

| Historical slip rate | Points |
|---------------------|--------|
| >50% of similar commitments slipped | 15 |
| 25-50% slipped | 8 |
| 10-25% slipped | 4 |
| <10% slipped | 0 |

**Ethical guardrail:** Pattern scoring is applied to commitment *categories* (e.g., "auth-related deadlines in Q1") not to individual people. The engine does not maintain personal reliability scores.

### Conflict Dimension (0-15 points)

Detects when signals about the same commitment tell contradictory stories.

| Condition | Points | Factor Text |
|-----------|--------|-------------|
| Owner says "on track" + Jira status = "To Do" (no progress) | 15 | "Stated on track but Jira shows no progress" |
| Two signals with directly contradictory status | 15 | "Conflicting signals detected" |
| Minor inconsistency | 5 | "Signals are inconsistent" |
| No contradiction | 0 | — |

### Cascading Dimension (0-10 points)

| Downstream Dependents | Points | Factor Text |
|----------------------|--------|-------------|
| 3+ commitments blocked | 10 | "N commitments depend on this" |
| 2 blocked | 8 | "2 commitments depend on this" |
| 1 blocked | 5 | "1 commitment depends on this" |
| 0 blocked | 0 | — |

Cascading impact is deliberately capped at 10 — it's a tiebreaker for prioritization, not a dominant factor.

---

## Risk Level Thresholds

```
Score   Level       Urgency
0-39    on_track    Monitor only
40-64   at_risk     Include in brief, consider nudge
65-79   overdue     Active intervention needed
80-100  critical    Immediate escalation
```

Thresholds are configurable per deployment. A team with a zero-tolerance culture may set `at_risk` to trigger at 30. A team comfortable with uncertainty may set it at 50.

---

## Explanation Generation

Every risk assessment includes a plain-language explanation generated from the factors array:

```go
func buildExplanation(level string, factors []string) string {
    if len(factors) == 0 {
        return "No risk factors identified."
    }
    if level == "on_track" {
        return fmt.Sprintf("On track. %s", joinFactors(factors))
    }
    verb := map[string]string{
        "at_risk":  "At risk:",
        "overdue":  "Overdue:",
        "critical": "Critical:",
    }[level]
    return fmt.Sprintf("%s %s", verb, joinFactors(factors))
}

// Output examples:
// "At risk: 8 days since last activity, 3 days to deadline."
// "Critical: Overdue by 5 days, 2 unresolved dependencies, 3 commitments blocked."
// "On track. No risk factors identified."
```

---

## Citation Requirement

Every `RiskAssessment.Citations` must link to the signals that produced each factor. A risk scorer that says "8 days since last activity" must cite the most recent evidence timestamp and URL. A scorer that detects "conflicting signals" must cite both conflicting signals.

If a factor cannot be cited, it is dropped from the assessment.

---

## Worked Example

**Scenario:** Payments API v2, due March 15, today is March 12.

- Last Jira update: March 4 (8 days ago)
- Alex's last Slack message about payments: March 6 (6 days ago)
- No commits to payments-api repo in 9 days
- Auth dependency: unresolved (auth team deadline March 12, not yet delivered)
- 1 downstream commitment: mobile team blocked on payments

**Scoring:**

| Dimension | Input | Points | Factor |
|-----------|-------|--------|--------|
| Temporal | 3 days to deadline | 15 | "3 days to deadline" |
| Staleness | 8 days no activity | 20 | "No activity in 8 days" |
| Compound | 3 days + 8 days | +15 | "Deadline imminent with no recent activity" |
| Dependency | 1 unresolved | 10 | "1 unresolved dependency (auth migration)" |
| Pattern | N/A (MVP) | 0 | — |
| Conflict | None detected | 0 | — |
| Cascading | 1 downstream | 5 | "1 commitment depends on this" |

**Total: 65 → Level: overdue**

**Explanation:** "Overdue: 3 days to deadline with no activity in 8 days, 1 unresolved auth dependency, 1 dependent commitment blocked."

**Citations:**
- "3 days to deadline" → Commitment record
- "No activity in 8 days" → Last Jira update (slack.com/..., JIR-234)
- "1 unresolved auth dependency" → Auth team commitment record
- "1 dependent commitment" → Mobile team commitment record

---

## Future: Machine Learning Enhancements (v0.3+)

Once the engine has 6+ months of labeled commitment outcome data:

1. **Slip rate prediction:** "Payments API commitments have historically slipped 40% of the time — add 8 points baseline."
2. **Sprint-end clustering:** "Commitments created in the last 3 days of a sprint complete at half the rate — add 5 points."
3. **Cross-team dependencies:** "Multi-team commitments slip 2x more than single-team — add 10 points for dependency type."

These patterns will be learned from data, not hard-coded. The rule-based foundation remains; ML layers add calibration on top.

The learning pipeline will use labeled training data (outcome: completed on time / slipped / cancelled) and logistic regression or gradient boosting — not deep learning, which would sacrifice interpretability.
