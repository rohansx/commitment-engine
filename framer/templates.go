package framer

import (
	"fmt"
	"strings"
	"time"

	commitment "github.com/rohansx/commitment-engine"
)

// toneTemplate renders a draft nudge message from commitment and risk data.
type toneTemplate func(c *commitment.Commitment, risk commitment.RiskAssessment) string

// templates maps tone names to their rendering functions.
var templates = map[string]toneTemplate{
	"check_in":         checkInTemplate,
	"direct":           directTemplate,
	"escalation":       escalationTemplate,
	"dependency_alert": dependencyAlertTemplate,
	"update":           updateTemplate,
}

func checkInTemplate(c *commitment.Commitment, _ commitment.RiskAssessment) string {
	owner := firstWord(c.Owner)
	if owner == "" {
		owner = "team"
	}
	return fmt.Sprintf("Hey %s — checking in on %s.%s Any blockers I can help clear?",
		owner, c.Statement, deadlineClause(c.Deadline))
}

func directTemplate(c *commitment.Commitment, risk commitment.RiskAssessment) string {
	owner := firstWord(c.Owner)
	if owner == "" {
		owner = "team"
	}
	return fmt.Sprintf("%s — %s is %s%s. Can we sync to unblock this?",
		owner, c.Statement, risk.Level, deadlineClause(c.Deadline))
}

func escalationTemplate(c *commitment.Commitment, risk commitment.RiskAssessment) string {
	owner := firstWord(c.Owner)
	stakeholders := strings.Join(c.Stakeholders, ", ")
	if stakeholders == "" {
		stakeholders = "stakeholders"
	}
	return fmt.Sprintf(
		"%s / %s — %s is now %s%s and requires immediate attention. Requesting current status and revised ETA.",
		owner, stakeholders, c.Statement, risk.Level, deadlineClause(c.Deadline))
}

func dependencyAlertTemplate(c *commitment.Commitment, _ commitment.RiskAssessment) string {
	return fmt.Sprintf(
		"Heads up: %s is blocked on dependencies.%s Please update status when dependencies are resolved.",
		c.Statement, deadlineClause(c.Deadline))
}

func updateTemplate(c *commitment.Commitment, risk commitment.RiskAssessment) string {
	return fmt.Sprintf("Team — status update on %s: %s%s.",
		c.Statement, risk.Level, deadlineClause(c.Deadline))
}

// deadlineClause returns a formatted deadline phrase, or empty string when nil.
func deadlineClause(deadline *time.Time) string {
	if deadline == nil {
		return ""
	}
	return fmt.Sprintf(" Deadline: %s.", deadline.Format("January 2, 2006"))
}

// firstWord extracts the first whitespace-delimited token (e.g. "alex smith" → "alex").
func firstWord(s string) string {
	fields := strings.Fields(s)
	if len(fields) == 0 {
		return ""
	}
	return fields[0]
}

// toneRationale returns a brief explanation for why a tone was chosen.
func toneRationale(tone string, risk commitment.RiskAssessment) string {
	switch tone {
	case "escalation":
		return fmt.Sprintf("risk level %q warrants stakeholder escalation", risk.Level)
	case "direct":
		return fmt.Sprintf("commitment is %q — direct follow-up required", risk.Level)
	case "dependency_alert":
		return "dependency-type commitment requires cross-team notification"
	case "update":
		return "status update for broadcast audience"
	default:
		return fmt.Sprintf("proactive check-in for %q commitment", risk.Level)
	}
}
