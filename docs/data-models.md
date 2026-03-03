# commitment-engine: Data Models

**Version:** 1.0 — March 2026

All types are JSON-serializable. The engine has **no opinion about storage** — the consuming application decides whether to use SQLite, Postgres, or in-memory.

---

## Core Types

### Signal

The raw input — any piece of content from any source.

```go
// Signal represents a raw input from any source
type Signal struct {
    ID        string            `json:"id"`
    Source    string            `json:"source"`     // "slack", "jira", "transcript", "github"
    Author    string            `json:"author"`
    Content   string            `json:"content"`
    Timestamp time.Time         `json:"timestamp"`
    URL       string            `json:"url"`        // Permalink to source
    Channel   string            `json:"channel"`    // Slack channel, Jira project, etc.
    ThreadID  string            `json:"thread_id"`  // For threaded conversations
    Metadata  map[string]string `json:"metadata"`   // e.g., jira_key, pr_number
}
```

**Source values:**
- `slack` — Slack message or thread reply
- `jira` — Jira ticket comment or status change
- `transcript` — Meeting transcript segment (Fireflies, Otter, etc.)
- `github` — Git commit message or PR description
- `linear` — Linear ticket or comment
- `email` — Email message (future)

---

### Commitment

The core tracked object. Everything the engine produces centers on this type.

```go
type Commitment struct {
    ID             string          `json:"id"`
    Statement      string          `json:"statement"`        // Normalized promise text
    Owner          string          `json:"owner"`            // Who made the commitment
    Stakeholders   []string        `json:"stakeholders"`     // Who cares about it
    Deadline       *time.Time      `json:"deadline"`
    Confidence     float64         `json:"confidence"`       // 0.0-1.0
    Type           CommitmentType  `json:"type"`
    Status         Status          `json:"status"`
    Risk           *RiskAssessment `json:"risk"`
    Evidence       []Evidence      `json:"evidence"`
    Citations      []Citation      `json:"citations"`
    Dependencies   []string        `json:"dependencies"`     // IDs of blocking commitments
    CreatedAt      time.Time       `json:"created_at"`
    ValidFrom      time.Time       `json:"valid_from"`       // When this version became current
    ValidUntil     *time.Time      `json:"valid_until"`      // nil = currently valid
    SupersededBy   *string         `json:"superseded_by"`    // ID of replacement commitment
    Reasoning      string          `json:"reasoning"`        // Why classified as commitment
}
```

### CommitmentType

```go
type CommitmentType string

const (
    CommitmentHard           CommitmentType = "hard"            // "I'll ship X by Friday"
    CommitmentSoft           CommitmentType = "soft"            // "We're aiming for end of sprint"
    CommitmentDependency     CommitmentType = "dependency"      // "We're blocked on auth team"
    CommitmentDeadlineChange CommitmentType = "deadline_change" // "Pushed to March 22"
)
```

**Semantics:**

| Type | Description | Example |
|------|-------------|---------|
| `hard` | Firm, time-bound promise with clear owner and deadline | "I'll ship the payments API by March 15" |
| `soft` | Aspirational or hedged — "aiming for", "we hope to" | "We're aiming to wrap up the TRD by end of sprint" |
| `dependency` | A blocker signal — not a commitment but critical context | "We're blocked on the auth team's API changes" |
| `deadline_change` | Modifies an existing commitment's timeline | "Actually, we pushed the launch to March 22" |

### Status

```go
type Status string

const (
    StatusDetected  Status = "detected"   // Extracted, awaiting human confirmation
    StatusConfirmed Status = "confirmed"  // Human-verified as real commitment
    StatusOnTrack   Status = "on_track"   // Evidence suggests active progress
    StatusAtRisk    Status = "at_risk"    // Risk score exceeds threshold
    StatusOverdue   Status = "overdue"    // Past deadline without completion evidence
    StatusCompleted Status = "completed"  // Evidence of completion detected
    StatusCancelled Status = "cancelled"  // Explicitly cancelled or superseded
)
```

**Lifecycle flow:**
```
detected → confirmed → on_track / at_risk / overdue → completed / cancelled
```

A commitment never moves directly from `detected` to `confirmed` without human review. This is the hallucination prevention gate.

---

### Evidence

Links a commitment to a source signal. Evidence is the raw material — Citations are the curated claims.

```go
type Evidence struct {
    ID           string    `json:"id"`
    CommitmentID string    `json:"commitment_id"`
    SourceType   string    `json:"source_type"`    // "slack", "jira", etc.
    SourceURL    string    `json:"source_url"`     // Clickable permalink
    Snippet      string    `json:"snippet"`        // Brief excerpt (not full text)
    Sentiment    string    `json:"sentiment"`      // "supports", "contradicts", "neutral"
    Timestamp    time.Time `json:"timestamp"`
    IngestedAt   time.Time `json:"ingested_at"`
}
```

**Sentiment values:**
- `supports` — this signal confirms the commitment is on track or was made
- `contradicts` — this signal conflicts with the commitment status or deadline
- `neutral` — related but doesn't directly support or contradict

**Design note on snippets:** Evidence stores a brief excerpt (typically one sentence), not the full source message. Full text is available at `SourceURL`. This minimizes PII exposure in the tracking system.

---

### Citation

Ties a specific claim in the output to its evidence source. Where Evidence is the raw signal, Citation is the curated link between a specific claim and a specific source.

```go
type Citation struct {
    Claim      string    `json:"claim"`       // The statement being backed
    SourceURL  string    `json:"source_url"`  // Where the evidence lives
    SourceType string    `json:"source_type"` // "slack", "jira", etc.
    Label      string    `json:"label"`       // Human-readable: "Slack, #eng-team, March 5"
    Timestamp  time.Time `json:"timestamp"`
}
```

**The iron rule:** If a claim cannot be cited, it is not made. The Citation Compiler enforces this — every output claim must resolve to at least one source.

---

### RiskAssessment

The output of the scoring engine.

```go
type RiskAssessment struct {
    Score        int        `json:"score"`        // 0-100
    Level        string     `json:"level"`        // "on_track", "at_risk", "overdue", "critical"
    Explanation  string     `json:"explanation"`  // Plain-language risk summary
    Factors      []string   `json:"factors"`      // Individual risk contributors
    Citations    []Citation `json:"citations"`    // Evidence backing the assessment
    CalculatedAt time.Time  `json:"calculated_at"`
}
```

**Score ranges:**

| Score | Level | Recommended Action |
|-------|-------|-------------------|
| 0-39 | on_track | No action |
| 40-64 | at_risk | Include in brief, consider nudge |
| 65-79 | overdue | Active intervention |
| 80-100 | critical | Immediate escalation |

---

### TimingDecision

The output of the timing engine — when and how urgently to surface information.

```go
type TimingDecision struct {
    ShouldSurface bool       `json:"should_surface"`
    SurfaceIn     string     `json:"surface_in"`      // "now", "today_brief", "this_week", "wait"
    Urgency       string     `json:"urgency"`         // "immediate", "today", "this_week", "monitor"
    Reason        string     `json:"reason"`
    CooldownUntil *time.Time `json:"cooldown_until"`  // Don't re-nudge before this
}
```

**SurfaceIn values:**
- `now` — surface immediately (critical risk or cascading failure)
- `today_brief` — include in today's digest
- `this_week` — include in weekly summary
- `wait` — don't surface yet (monitor only)

---

### Nudge

A drafted intervention message awaiting human approval before sending.

```go
type Nudge struct {
    ID           string     `json:"id"`
    CommitmentID string     `json:"commitment_id"`
    Draft        string     `json:"draft"`       // The message text
    Rationale    string     `json:"rationale"`   // Why this nudge was generated
    Tone         string     `json:"tone"`        // "check_in", "escalation", "dependency_alert"
    Recipient    string     `json:"recipient"`
    Channel      string     `json:"channel"`     // "slack_dm", "slack_channel", "email"
    Urgency      string     `json:"urgency"`
    Citations    []Citation `json:"citations"`   // Evidence backing the nudge claims
    Status       string     `json:"status"`      // "drafted", "approved", "sent", "dismissed"
    CreatedAt    time.Time  `json:"created_at"`
}
```

**Tone values:**
- `check_in` — gentle first contact, offer of help
- `direct` — more direct follow-up after no response
- `escalation` — stakeholder notification after repeated silence
- `dependency_alert` — informing a downstream team of a blocker
- `update` — broadcast timeline or status change

**Status flow:** `drafted` → `approved` → `sent` | `dismissed`

A nudge is **never sent automatically.** The engine drafts; humans approve and send.

---

### ProcessOutput

The complete output of `engine.Process(batch)`.

```go
type ProcessOutput struct {
    NewCommitments     []Commitment     `json:"new_commitments"`      // Newly detected
    UpdatedCommitments []Commitment     `json:"updated_commitments"`  // Status/risk changed
    RiskAlerts         []RiskAssessment `json:"risk_alerts"`          // Commitments at/above risk threshold
    SuggestedNudges    []Nudge          `json:"suggested_nudges"`     // Drafted but not sent
    BriefItems         []BriefItem      `json:"brief_items"`          // For daily/weekly digest
    ReviewQueue        []Commitment     `json:"review_queue"`         // Low confidence, needs human
}

type BriefItem struct {
    CommitmentID string     `json:"commitment_id"`
    Summary      string     `json:"summary"`
    Priority     string     `json:"priority"`   // "high", "medium", "low"
    Citations    []Citation `json:"citations"`
}
```

---

## Temporal Tracking

Deadline changes are common. The engine preserves history using bi-temporal modeling:

```go
// Initial commitment detected March 1
{
    id:           "commit-001",
    statement:    "Ship payments API by March 15",
    deadline:     "2026-03-15",
    valid_from:   "2026-03-01",
    valid_until:  nil,          // currently active
    superseded_by: nil
}

// Deadline change detected March 10: "actually, we pushed to March 22"
// OLD record:
{
    id:           "commit-001",
    valid_until:  "2026-03-10",
    superseded_by: "commit-001-v2"
}

// NEW record:
{
    id:           "commit-001-v2",
    statement:    "Ship payments API by March 22",
    deadline:     "2026-03-22",
    valid_from:   "2026-03-10",
    valid_until:  nil
}
```

This preserves audit trails and enables retrospective analysis: "the original deadline was March 15, it slipped 7 days to March 22."

---

## Batch Input

```go
type Batch struct {
    Signals         []Signal           `json:"signals"`
    KnownCommitments []Commitment      `json:"known_commitments"` // Existing state to correlate against
    TeamMembers     []string           `json:"team_members"`      // For owner validation
    Config          *BatchConfig       `json:"config,omitempty"`  // Override global config for this batch
}

type BatchConfig struct {
    ConfidenceThreshold *float64 `json:"confidence_threshold,omitempty"`
    RiskThreshold       *int     `json:"risk_threshold,omitempty"`
}
```

`KnownCommitments` allows the engine to correlate new signals against existing tracked commitments — detecting deadline changes, progress updates, and completion evidence for previously detected items.

---

## JSON Serialization Notes

- All `time.Time` fields serialize as RFC3339 strings (`"2026-03-15T14:30:00Z"`)
- Pointer fields (`*time.Time`, `*string`) serialize as `null` when nil
- Empty slices serialize as `[]` not `null`
- Confidence is always `0.0-1.0` float (never percentage integer)
- Score is always `0-100` integer

All types pass `encoding/json` round-trip without data loss.
