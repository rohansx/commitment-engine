# commitment-engine: Hallucination Mitigation

**Version:** 1.0 — March 2026

---

## Why This Matters

LLMs hallucinate. For a system that creates tracked commitments and generates nudge messages, hallucination is **catastrophic**. Generating a tracked commitment from a hallucinated promise — or sending a nudge about something the person never said — destroys user trust permanently. This cannot be fixed with a retraction; the damage is done.

This document describes our four-layer hallucination mitigation approach, why we chose it over more complex alternatives, and what the limits of the approach are.

---

## What We're Protecting Against

| Hallucination Type | Example | Impact |
|-------------------|---------|--------|
| Invented commitment | LLM reads a casual mention and creates a tracked promise nobody made | Creates false obligation, erodes trust |
| Wrong owner | LLM attributes commitment to Alex when Sam made it | Sends nudge to wrong person, causes confusion |
| Fabricated deadline | LLM invents "March 15" from context when no deadline was stated | Creates false urgency, incorrect risk scoring |
| Invented evidence | LLM claims Jira ticket exists when it doesn't | Citation links to nothing, breaks trust in citations |
| Contradictory extraction | LLM extracts conflicting fields (is_commitment=true, type=none) | Inconsistent state in tracking system |

---

## Layer 1: Structured Output Enforcement

**What it prevents:** Format hallucinations — LLM inventing fields, returning unstructured text, or producing JSON that doesn't match our schema.

Using `instructor-go` or the Anthropic SDK's structured output support, the LLM **must** return valid JSON matching our Go struct definition:

```go
type ClassificationResult struct {
    IsCommitment    bool    `json:"is_commitment"`
    Type            string  `json:"type" jsonschema:"enum=hard,soft,dependency,deadline_change,none"`
    Confidence      float64 `json:"confidence"`
    Statement       string  `json:"statement"`
    Owner           string  `json:"owner"`
    Deadline        string  `json:"deadline"`        // ISO-8601 or ""
    Reasoning       string  `json:"reasoning"`
    RejectionReason string  `json:"rejection_reason"`
}
```

If the LLM returns malformed output, the SDK retries up to 3 times with exponential backoff. If all retries fail, the signal is routed to the human review queue as "unclassifiable."

**Why this works:** Modern LLM tool use / structured output modes (Anthropic's `betas=["output-128k-2025-02-19"]`, OpenAI's `response_format={"type": "json_schema"}`) are highly reliable at producing valid JSON. This layer eliminates an entire class of hallucinations with minimal overhead.

**Limits:** This prevents format hallucinations but not semantic hallucinations. The LLM can still confidently return well-formatted JSON with wrong content.

---

## Layer 2: Rule-Based Validation

**What it prevents:** Obvious semantic errors — dates in the past, unknown owners, impossible confidence values.

Before any LLM output enters the system, it passes through deterministic validators:

```go
func validateClassification(result ClassificationResult, signal Signal, team []string) []ValidationError {
    errors := []ValidationError{}

    // Date validation
    if result.Deadline != "" {
        deadline, err := time.Parse(time.RFC3339, result.Deadline)
        if err != nil {
            errors = append(errors, ValidationError{Field: "deadline", Issue: "unparseable date"})
        } else if deadline.Before(signal.Timestamp) {
            errors = append(errors, ValidationError{Field: "deadline", Issue: "deadline is in the past relative to signal"})
        } else if deadline.After(signal.Timestamp.AddDate(1, 0, 0)) {
            errors = append(errors, ValidationError{Field: "deadline", Issue: "deadline more than 1 year out — flag for review"})
        }
    }

    // Owner validation
    if result.Owner != "" && !isMember(result.Owner, team) {
        errors = append(errors, ValidationError{Field: "owner", Issue: "owner not in known team members"})
    }

    // Confidence bounds
    if result.Confidence < 0 || result.Confidence > 1 {
        errors = append(errors, ValidationError{Field: "confidence", Issue: "confidence out of range"})
    }

    // Contradiction check
    if result.IsCommitment && result.Type == "none" {
        errors = append(errors, ValidationError{Field: "type", Issue: "is_commitment=true but type=none"})
    }

    return errors
}
```

Any validation errors trigger one of:
- **Soft errors** (unknown owner, far future deadline): route to review queue with error context
- **Hard errors** (unparseable date, contradictory fields): reject the extraction, route to review queue

**Why this works:** Many LLM hallucinations are factually impossible by simple rules. A deadline that predates the message is categorically wrong. An owner name that matches no known team member is almost certainly a hallucination.

**Limits:** Doesn't catch semantically plausible but incorrect extractions — e.g., a real deadline but the wrong one, or a real team member but not the one who made the commitment.

---

## Layer 3: Follow-Up Verification

**What it prevents:** Medium-confidence errors — extractions that pass format checks and rule validation but may still be incorrect.

Adapted from the **ChatExtract methodology** (Polak & Morgan, Nature Communications 2024), which demonstrated that follow-up verification questions improve extraction precision from ~75% to ~91%.

For commitments with confidence between 70-90%, we send a second LLM call:

```go
func (v *Verifier) Verify(signal Signal, extraction ClassificationResult) (ClassificationResult, error) {
    if extraction.Confidence < 0.70 || extraction.Confidence > 0.90 {
        return extraction, nil // Only verify the middle band
    }

    verificationPrompt := fmt.Sprintf(`
You previously classified this message as a commitment.
Please verify your classification by answering these questions:

Original message: "%s"

Your extraction:
- Statement: "%s"
- Owner: "%s"
- Deadline: "%s"
- Confidence: %.2f

Questions:
1. Does the message explicitly name "%s" as the person making this commitment, or did you infer ownership?
2. Is "%s" the actual deadline stated in the message, or did you derive/infer it?
3. Is the commitment genuinely firm, or does the language suggest hedging or aspiration?

Respond in JSON: {"owner_explicit": bool, "deadline_explicit": bool, "is_firm": bool, "revised_confidence": float}
`, signal.Content, extraction.Statement, extraction.Owner, extraction.Deadline,
        extraction.Confidence, extraction.Owner, extraction.Deadline)

    // Adjust confidence based on verification answers
    // Inferred owner or deadline → reduce confidence
    // Hedged language confirmed → reclassify as soft or reject
}
```

If the verification call reveals:
- Owner was inferred (not explicitly stated) → reduce confidence by 0.15, mark owner as "inferred"
- Deadline was inferred → reduce confidence by 0.10, mark deadline as "inferred"
- Language is hedged → reclassify as `soft` or route to review queue

**Why this works:** The purposeful redundancy forces the model to reconsider its extraction against specific dimensions. The original extraction is often over-confident on inferred fields. Published results from ChatExtract show ~30% error reduction with follow-up verification.

**Limits:** Adds one API call per medium-confidence extraction (additional latency and cost). The verifying model can reinforce the original model's errors if both are wrong in the same direction.

---

## Layer 4: Human Confirmation

**What it prevents:** Everything the first three layers miss. The final gate.

Every new commitment enters the system in `detected` status. It becomes `confirmed` only after a human reviews and approves it. The engine never surfaces nudges or risk alerts for unconfirmed commitments.

The human review interface (in CoS Assistant, or the application layer for library users) presents:

```
New commitment detected:
  Statement: "I'll ship the payments API by March 15"
  Owner:     Alex Chen
  Deadline:  March 15, 2026
  Confidence: 87%

  Source: Slack #eng-team, March 1, 2026
  [View source message ↗]

  The engine says: "Explicit hard commitment with specific deadline. High confidence."

  [Confirm commitment]  [Edit details]  [Dismiss — not a commitment]
```

A human who saw the original conversation can validate or correct the extraction before it enters the tracking pipeline.

**This is the ultimate hallucination prevention:** No automated system can reliably replace this check for a trust-sensitive application. The human confirmation step is not optional for production use.

**Anti-friction design:** For high-confidence extractions (>90%), the confirmation UI is one click — no friction, just a sanity check. For low-confidence extractions (<70%), the UI shows the full review interface with context. The goal is to make confirmation easy enough that it's not skipped, but not so burdensome that it becomes a bottleneck.

---

## What We're NOT Building

### Full SVO Extraction Pipeline

The Gemini spec describes Subject-Verb-Object parsing with spaCy, negation handling, and trigram fallback. This was appropriate for NLP research before large language models. LLMs with structured output handle intent extraction more accurately and with less code. We don't need a custom NLP pipeline.

### Fine-Tuned BERT/CodeBERT Classifiers

Fine-tuning requires labeled datasets we don't have on day one. The Switchboard Dialog Act Corpus (122K utterances) contains general conversation, not engineering team commitments. Fine-tuning is a v1.0+ task when we have labeled outcome data from real usage.

### CoVeGAT Pipeline

CoVeGAT (Chain-of-Verification + Graph Attention Networks) is a real framework published at the R2LM 2025 workshop (ACL). It demonstrates meaningful hallucination reduction through BERT-based entity embeddings, graph construction, and GAT inference. However:

- It requires significant ML infrastructure (BERT embeddings, graph database, GAT inference server)
- Marginal benefit over our 4-layer approach for this specific use case
- The Chain-of-Verification technique (Layer 3 above) is the key insight from that work, and we implement it without the GAT overhead

We implement the core verification concept without the heavyweight infrastructure.

---

## Tracking Hallucination Rate

The system tracks false positive rate across confirmed/dismissed commitments in the review queue:

```
Hallucination rate = dismissed_as_not_commitment / total_routed_to_review × 100
```

**Target:** <10% false positive rate at the review queue. If it exceeds 15%, the classification prompt needs retuning.

This metric is surfaced to operators in the CoS Assistant admin panel. For library users, it's available in the `ProcessOutput.ReviewQueue` statistics.

---

## Summary

| Layer | Technique | Catches | Cost |
|-------|-----------|---------|------|
| 1 | Structured output enforcement | Format hallucinations | Near-zero (built into SDK) |
| 2 | Rule-based validation | Impossible values, contradictions | Near-zero (deterministic) |
| 3 | Follow-up verification | Mid-confidence inferences | 1 additional API call per medium-confidence result |
| 4 | Human confirmation | Everything else | Human review time |

Layers 1-3 reduce the error rate before human review. Layer 4 is the final safety net and the mechanism by which the engine builds a feedback loop for continuous improvement.
