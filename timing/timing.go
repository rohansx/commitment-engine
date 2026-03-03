// Package timing implements the timing decision engine for the commitment-engine.
//
// The engine applies a five-rule decision tree to decide whether and when to
// surface information about a commitment:
//
//  1. Cooldown — respect the minimum gap between nudges for the same commitment
//  2. Quiet hours — hold nudges outside working hours / weekends for the daily brief
//  3. Critical / overdue with dependents — surface immediately
//  4. At-risk + approaching deadline — surface in today's brief
//  5. Moderate risk — surface in this week's brief
package timing

import (
	"time"

	commitment "github.com/rohansx/commitment-engine"
)

// Timer decides when to surface information about a commitment.
type Timer interface {
	// Decide returns a TimingDecision for the given commitment, risk, and nudge
	// history.
	Decide(c *commitment.Commitment, risk commitment.RiskAssessment, history []commitment.Nudge) commitment.TimingDecision
}

// timer is the v0.2.0 implementation.
type timer struct {
	cfg   Config
	clock Clock
	loc   *time.Location
}

// New returns a Timer with DefaultConfig and the system clock.
func New() Timer {
	return NewWithConfig(DefaultConfig())
}

// NewWithConfig returns a Timer with the given config and the system clock.
func NewWithConfig(cfg Config) Timer {
	return NewWithClock(cfg, realClock{})
}

// NewWithClock returns a Timer with the given config and clock. Intended for
// use in tests where a deterministic clock is required.
func NewWithClock(cfg Config, clk Clock) Timer {
	loc, err := time.LoadLocation(cfg.Timezone)
	if err != nil {
		loc = time.UTC
	}
	return &timer{cfg: cfg, clock: clk, loc: loc}
}

// Decide applies the five-rule decision tree to determine whether and when to
// surface information about a commitment.
func (t *timer) Decide(c *commitment.Commitment, risk commitment.RiskAssessment, history []commitment.Nudge) commitment.TimingDecision {
	now := t.clock.Now()

	// Rule 1: Respect cooldown.
	if last := mostRecentNudge(c.ID, history); last != nil {
		daysSince := int(now.Sub(last.CreatedAt).Hours() / 24)
		if daysSince < t.cfg.CooldownDays {
			cooldownEnd := last.CreatedAt.Add(time.Duration(t.cfg.CooldownDays) * 24 * time.Hour)
			return commitment.TimingDecision{
				ShouldSurface: false,
				SurfaceIn:     "wait",
				Urgency:       "monitor",
				Reason:        "cooldown active",
				CooldownUntil: &cooldownEnd,
			}
		}
	}

	// Rule 2: Respect quiet hours (weekends + outside working hours).
	if t.isQuietTime(now) {
		return commitment.TimingDecision{
			ShouldSurface: false,
			SurfaceIn:     "today_brief",
			Urgency:       "today",
			Reason:        "quiet hours — scheduled for today brief",
		}
	}

	// Rule 3: Critical, or overdue with downstream dependents → immediate.
	if risk.Level == "critical" || (risk.Level == "overdue" && len(c.Dependencies) > 0) {
		return commitment.TimingDecision{
			ShouldSurface: true,
			SurfaceIn:     "now",
			Urgency:       "immediate",
			Reason:        "critical risk requires immediate attention",
		}
	}

	// Rule 4: At-risk + deadline ≤ 5 days → today's brief.
	if risk.Level == "at_risk" && c.Deadline != nil {
		daysUntil := int(c.Deadline.Sub(now).Hours() / 24)
		if daysUntil <= 5 {
			return commitment.TimingDecision{
				ShouldSurface: true,
				SurfaceIn:     "today_brief",
				Urgency:       "today",
				Reason:        "at-risk commitment approaching deadline",
			}
		}
	}

	// Rule 5: Moderate risk → weekly brief.
	if risk.Score >= 40 {
		return commitment.TimingDecision{
			ShouldSurface: true,
			SurfaceIn:     "this_week",
			Urgency:       "this_week",
			Reason:        "risk score warrants weekly review",
		}
	}

	return commitment.TimingDecision{
		ShouldSurface: false,
		SurfaceIn:     "wait",
		Urgency:       "monitor",
		Reason:        "risk score below threshold",
	}
}

// isQuietTime returns true if now falls outside the configured working window
// or on a quiet weekend.
func (t *timer) isQuietTime(now time.Time) bool {
	local := now.In(t.loc)
	if t.cfg.WeekendQuiet {
		wd := local.Weekday()
		if wd == time.Saturday || wd == time.Sunday {
			return true
		}
	}
	hour := local.Hour()
	return hour < t.cfg.QuietHourStart || hour >= t.cfg.QuietHourEnd
}

// mostRecentNudge returns the most recent nudge for the given commitment ID,
// or nil if none exists.
func mostRecentNudge(commitmentID string, history []commitment.Nudge) *commitment.Nudge {
	var latest *commitment.Nudge
	for i := range history {
		n := &history[i]
		if n.CommitmentID != commitmentID {
			continue
		}
		if latest == nil || n.CreatedAt.After(latest.CreatedAt) {
			latest = n
		}
	}
	return latest
}
