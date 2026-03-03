package commitment

import "time"

// Signal represents a raw input from any source.
type Signal struct {
	ID        string            `json:"id"`
	Source    string            `json:"source"`    // "slack", "jira", "transcript", "github"
	Author    string            `json:"author"`
	Content   string            `json:"content"`
	Timestamp time.Time         `json:"timestamp"`
	URL       string            `json:"url"`       // Permalink to source
	Channel   string            `json:"channel"`   // Slack channel, Jira project, etc.
	ThreadID  string            `json:"thread_id"` // For threaded conversations
	Metadata  map[string]string `json:"metadata"`  // e.g., jira_key, pr_number
}

// CommitmentType classifies the kind of tracked commitment.
type CommitmentType string

const (
	CommitmentHard           CommitmentType = "hard"            // "I'll ship X by Friday"
	CommitmentSoft           CommitmentType = "soft"            // "We're aiming for end of sprint"
	CommitmentDependency     CommitmentType = "dependency"      // "We're blocked on auth team"
	CommitmentDeadlineChange CommitmentType = "deadline_change" // "Pushed to March 22"
)

// Status tracks the lifecycle of a commitment.
type Status string

const (
	StatusDetected  Status = "detected"  // Extracted, awaiting human confirmation
	StatusConfirmed Status = "confirmed" // Human-verified as real commitment
	StatusOnTrack   Status = "on_track"  // Evidence suggests active progress
	StatusAtRisk    Status = "at_risk"   // Risk score exceeds threshold
	StatusOverdue   Status = "overdue"   // Past deadline without completion evidence
	StatusCompleted Status = "completed" // Evidence of completion detected
	StatusCancelled Status = "cancelled" // Explicitly cancelled or superseded
)

// Evidence links a commitment to a source signal.
type Evidence struct {
	ID           string    `json:"id"`
	CommitmentID string    `json:"commitment_id"`
	SourceType   string    `json:"source_type"` // "slack", "jira", etc.
	SourceURL    string    `json:"source_url"`  // Clickable permalink
	Snippet      string    `json:"snippet"`     // Brief excerpt (not full text)
	Sentiment    string    `json:"sentiment"`   // "supports", "contradicts", "neutral"
	Timestamp    time.Time `json:"timestamp"`
	IngestedAt   time.Time `json:"ingested_at"`
}

// Citation ties a specific claim in the output to its evidence source.
type Citation struct {
	Claim      string    `json:"claim"`       // The statement being backed
	SourceURL  string    `json:"source_url"`  // Where the evidence lives
	SourceType string    `json:"source_type"` // "slack", "jira", etc.
	Label      string    `json:"label"`       // Human-readable: "Slack, #eng-team, March 5"
	Timestamp  time.Time `json:"timestamp"`
}

// RiskAssessment is the output of the scoring engine.
type RiskAssessment struct {
	Score        int        `json:"score"`        // 0-100
	Level        string     `json:"level"`        // "on_track", "at_risk", "overdue", "critical"
	Explanation  string     `json:"explanation"`  // Plain-language risk summary
	Factors      []string   `json:"factors"`      // Individual risk contributors
	Citations    []Citation `json:"citations"`    // Evidence backing the assessment
	CalculatedAt time.Time  `json:"calculated_at"`
}

// TimingDecision is the output of the timing engine.
type TimingDecision struct {
	ShouldSurface bool       `json:"should_surface"`
	SurfaceIn     string     `json:"surface_in"` // "now", "today_brief", "this_week", "wait"
	Urgency       string     `json:"urgency"`    // "immediate", "today", "this_week", "monitor"
	Reason        string     `json:"reason"`
	CooldownUntil *time.Time `json:"cooldown_until"` // Don't re-nudge before this
}

// Nudge is a drafted intervention message awaiting human approval.
type Nudge struct {
	ID           string     `json:"id"`
	CommitmentID string     `json:"commitment_id"`
	Draft        string     `json:"draft"`     // The message text
	Rationale    string     `json:"rationale"` // Why this nudge was generated
	Tone         string     `json:"tone"`      // "check_in", "escalation", "dependency_alert"
	Recipient    string     `json:"recipient"`
	Channel      string     `json:"channel"` // "slack_dm", "slack_channel", "email"
	Urgency      string     `json:"urgency"`
	Citations    []Citation `json:"citations"` // Evidence backing the nudge claims
	Status       string     `json:"status"`    // "drafted", "approved", "sent", "dismissed"
	CreatedAt    time.Time  `json:"created_at"`
}

// Commitment is the core tracked object.
type Commitment struct {
	ID           string         `json:"id"`
	Statement    string         `json:"statement"`    // Normalized promise text
	Owner        string         `json:"owner"`        // Who made the commitment
	Stakeholders []string       `json:"stakeholders"` // Who cares about it
	Deadline     *time.Time     `json:"deadline"`
	Confidence   float64        `json:"confidence"` // 0.0-1.0
	Type         CommitmentType `json:"type"`
	Status       Status         `json:"status"`
	Risk         *RiskAssessment `json:"risk"`
	Evidence     []Evidence     `json:"evidence"`
	Citations    []Citation     `json:"citations"`
	Dependencies []string       `json:"dependencies"`  // IDs of blocking commitments
	CreatedAt    time.Time      `json:"created_at"`
	ValidFrom    time.Time      `json:"valid_from"`    // When this version became current
	ValidUntil   *time.Time     `json:"valid_until"`   // nil = currently valid
	SupersededBy *string        `json:"superseded_by"` // ID of replacement commitment
	Reasoning    string         `json:"reasoning"`     // Why classified as commitment
}

// TeamMember describes a person in the commitment-tracking pod.
// Populate Batch.TeamMembers so the engine can resolve owner names to
// platform IDs and derive nudge tone from the relationship field.
type TeamMember struct {
	Name         string `json:"name"`
	Email        string `json:"email,omitempty"`
	SlackUserID  string `json:"slack_user_id,omitempty"`
	JiraUserID   string `json:"jira_user_id,omitempty"`
	Role         string `json:"role"` // "admin", "member", "viewer"
	// Relationship describes how this member relates to the batch Sender.
	// The framer uses this for tone selection.
	// Values: "manager" (they report to Sender), "peer", "cross_team", "broadcast".
	Relationship string `json:"relationship,omitempty"`
}

// NudgeContext carries relationship and delivery preferences for nudge
// generation. The engine derives this from Batch.TeamMembers when framing
// nudges and passes it to the framer for tone selection.
type NudgeContext struct {
	Sender       string `json:"sender"`             // Who is triggering the nudge
	Relationship string `json:"relationship"`        // "manager", "peer", "cross_team", "broadcast"
	Channel      string `json:"channel"`             // "slack_dm", "slack_channel", "email"
	PriorNudges  int    `json:"prior_nudges"`        // Previous nudges sent for this commitment
}

// BriefItem is a summary item for daily/weekly digest.
type BriefItem struct {
	CommitmentID string     `json:"commitment_id"`
	Summary      string     `json:"summary"`
	Priority     string     `json:"priority"` // "high", "medium", "low"
	Citations    []Citation `json:"citations"`
}

// ProcessOutput is the complete output of engine.Process(batch).
type ProcessOutput struct {
	NewCommitments     []Commitment     `json:"new_commitments"`     // Newly detected
	UpdatedCommitments []Commitment     `json:"updated_commitments"` // Status/risk changed
	RiskAlerts         []RiskAssessment `json:"risk_alerts"`         // Commitments at/above risk threshold
	SuggestedNudges    []Nudge          `json:"suggested_nudges"`    // Drafted but not sent
	BriefItems         []BriefItem      `json:"brief_items"`         // For daily/weekly digest
	ReviewQueue        []Commitment     `json:"review_queue"`        // Low confidence, needs human
}

// Batch is the input to engine.Process().
type Batch struct {
	Signals          []Signal     `json:"signals"`
	KnownCommitments []Commitment `json:"known_commitments"` // Existing state to correlate against
	TeamMembers      []TeamMember `json:"team_members"`      // For owner resolution and nudge tone
	Sender           string       `json:"sender,omitempty"`  // Who is running this batch (for nudge context)
	Config           *BatchConfig `json:"config,omitempty"`  // Override global config for this batch
}

// BatchConfig allows per-batch overrides of global config thresholds.
type BatchConfig struct {
	ConfidenceThreshold *float64 `json:"confidence_threshold,omitempty"`
	RiskThreshold       *int     `json:"risk_threshold,omitempty"`
}
