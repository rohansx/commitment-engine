package timing_test

import (
	"testing"
	"time"

	commitment "github.com/rohansx/commitment-engine"
	"github.com/rohansx/commitment-engine/timing"
)

// monday10am is a Monday at 10:00 UTC — a normal working hour, no cooldown issues.
var monday10am = time.Date(2026, 3, 9, 10, 0, 0, 0, time.UTC)

func newTimer(cfg timing.Config, t time.Time) timing.Timer {
	return timing.NewWithClock(cfg, timing.MockClock{T: t})
}

func defaultTimer(t time.Time) timing.Timer {
	return newTimer(timing.DefaultConfig(), t)
}

func TestTiming_CooldownActive(t *testing.T) {
	tmr := defaultTimer(monday10am)
	c := &commitment.Commitment{ID: "c-001"}
	risk := commitment.RiskAssessment{Score: 50, Level: "at_risk"}

	// Last nudge 1 day ago — within 3-day cooldown.
	history := []commitment.Nudge{
		{CommitmentID: "c-001", CreatedAt: monday10am.Add(-24 * time.Hour)},
	}
	d := tmr.Decide(c, risk, history)

	if d.ShouldSurface {
		t.Error("expected ShouldSurface=false during cooldown")
	}
	if d.SurfaceIn != "wait" {
		t.Errorf("expected SurfaceIn=wait, got %q", d.SurfaceIn)
	}
	if d.CooldownUntil == nil {
		t.Error("expected CooldownUntil to be set during cooldown")
	}
}

func TestTiming_CooldownExpired(t *testing.T) {
	tmr := defaultTimer(monday10am)
	c := &commitment.Commitment{ID: "c-001"}
	risk := commitment.RiskAssessment{Score: 50, Level: "at_risk"}

	// Last nudge 4 days ago — cooldown (3d) has elapsed.
	history := []commitment.Nudge{
		{CommitmentID: "c-001", CreatedAt: monday10am.Add(-4 * 24 * time.Hour)},
	}
	// Deadline in 3 days satisfies rule 4 (at_risk + deadline ≤5).
	deadline := monday10am.Add(3 * 24 * time.Hour)
	c.Deadline = &deadline

	d := tmr.Decide(c, risk, history)

	if !d.ShouldSurface {
		t.Error("expected ShouldSurface=true when cooldown is expired")
	}
}

func TestTiming_CooldownOnlyTracksOwnCommitment(t *testing.T) {
	tmr := defaultTimer(monday10am)
	c := &commitment.Commitment{ID: "c-001"}
	risk := commitment.RiskAssessment{Score: 55, Level: "at_risk"}
	deadline := monday10am.Add(2 * 24 * time.Hour)
	c.Deadline = &deadline

	// Nudge history contains a recent nudge, but for a different commitment.
	history := []commitment.Nudge{
		{CommitmentID: "c-OTHER", CreatedAt: monday10am.Add(-1 * time.Hour)},
	}
	d := tmr.Decide(c, risk, history)

	// Should proceed past cooldown check and reach rule 4.
	if !d.ShouldSurface {
		t.Error("expected ShouldSurface=true — other commitment's nudge should not block")
	}
}

func TestTiming_QuietHours_BeforeWork(t *testing.T) {
	// 7am — before QuietHourStart (9am).
	early := time.Date(2026, 3, 9, 7, 0, 0, 0, time.UTC)
	tmr := defaultTimer(early)

	c := &commitment.Commitment{ID: "c-002"}
	risk := commitment.RiskAssessment{Score: 70, Level: "overdue"}

	d := tmr.Decide(c, risk, nil)

	if d.ShouldSurface {
		t.Error("expected ShouldSurface=false during quiet hours")
	}
	if d.SurfaceIn != "today_brief" {
		t.Errorf("expected SurfaceIn=today_brief, got %q", d.SurfaceIn)
	}
}

func TestTiming_QuietHours_AfterWork(t *testing.T) {
	// 8pm — at or after QuietHourEnd (19).
	evening := time.Date(2026, 3, 9, 20, 0, 0, 0, time.UTC)
	tmr := defaultTimer(evening)

	c := &commitment.Commitment{ID: "c-003"}
	risk := commitment.RiskAssessment{Score: 70, Level: "overdue"}

	d := tmr.Decide(c, risk, nil)

	if d.ShouldSurface {
		t.Error("expected ShouldSurface=false after work hours")
	}
	if d.SurfaceIn != "today_brief" {
		t.Errorf("expected SurfaceIn=today_brief, got %q", d.SurfaceIn)
	}
}

func TestTiming_WeekendQuiet(t *testing.T) {
	// Saturday 10am.
	saturday := time.Date(2026, 3, 7, 10, 0, 0, 0, time.UTC)
	tmr := defaultTimer(saturday)

	c := &commitment.Commitment{ID: "c-004"}
	risk := commitment.RiskAssessment{Score: 80, Level: "critical"}

	d := tmr.Decide(c, risk, nil)

	if d.ShouldSurface {
		t.Error("expected ShouldSurface=false on weekend")
	}
	if d.SurfaceIn != "today_brief" {
		t.Errorf("expected SurfaceIn=today_brief on weekend, got %q", d.SurfaceIn)
	}
}

func TestTiming_WeekendQuietDisabled(t *testing.T) {
	saturday := time.Date(2026, 3, 7, 10, 0, 0, 0, time.UTC)
	cfg := timing.DefaultConfig()
	cfg.WeekendQuiet = false
	tmr := newTimer(cfg, saturday)

	c := &commitment.Commitment{ID: "c-005"}
	risk := commitment.RiskAssessment{Score: 80, Level: "critical"}

	d := tmr.Decide(c, risk, nil)

	if !d.ShouldSurface {
		t.Error("expected ShouldSurface=true when WeekendQuiet is disabled")
	}
	if d.SurfaceIn != "now" {
		t.Errorf("expected SurfaceIn=now for critical risk, got %q", d.SurfaceIn)
	}
}

func TestTiming_Critical_Immediate(t *testing.T) {
	tmr := defaultTimer(monday10am)
	c := &commitment.Commitment{ID: "c-006"}
	risk := commitment.RiskAssessment{Score: 85, Level: "critical"}

	d := tmr.Decide(c, risk, nil)

	if !d.ShouldSurface {
		t.Error("expected ShouldSurface=true for critical risk")
	}
	if d.SurfaceIn != "now" {
		t.Errorf("expected SurfaceIn=now, got %q", d.SurfaceIn)
	}
	if d.Urgency != "immediate" {
		t.Errorf("expected Urgency=immediate, got %q", d.Urgency)
	}
}

func TestTiming_Overdue_WithDependents_Immediate(t *testing.T) {
	tmr := defaultTimer(monday10am)
	c := &commitment.Commitment{
		ID:           "c-007",
		Dependencies: []string{"c-dep-1", "c-dep-2"},
	}
	risk := commitment.RiskAssessment{Score: 70, Level: "overdue"}

	d := tmr.Decide(c, risk, nil)

	if !d.ShouldSurface {
		t.Error("expected ShouldSurface=true for overdue with dependents")
	}
	if d.SurfaceIn != "now" {
		t.Errorf("expected SurfaceIn=now, got %q", d.SurfaceIn)
	}
	if d.Urgency != "immediate" {
		t.Errorf("expected Urgency=immediate, got %q", d.Urgency)
	}
}

func TestTiming_Overdue_NoDependents_FallsThrough(t *testing.T) {
	tmr := defaultTimer(monday10am)
	c := &commitment.Commitment{ID: "c-008"} // no Dependencies
	risk := commitment.RiskAssessment{Score: 70, Level: "overdue"}

	d := tmr.Decide(c, risk, nil)

	// Falls through to rule 5 (score ≥ 40).
	if !d.ShouldSurface {
		t.Error("expected ShouldSurface=true for overdue with score ≥ 40")
	}
	if d.SurfaceIn != "this_week" {
		t.Errorf("expected SurfaceIn=this_week, got %q", d.SurfaceIn)
	}
}

func TestTiming_AtRisk_DeadlineSoon_TodayBrief(t *testing.T) {
	tmr := defaultTimer(monday10am)
	deadline := monday10am.Add(3 * 24 * time.Hour)
	c := &commitment.Commitment{ID: "c-009", Deadline: &deadline}
	risk := commitment.RiskAssessment{Score: 45, Level: "at_risk"}

	d := tmr.Decide(c, risk, nil)

	if !d.ShouldSurface {
		t.Error("expected ShouldSurface=true for at_risk + deadline ≤ 5 days")
	}
	if d.SurfaceIn != "today_brief" {
		t.Errorf("expected SurfaceIn=today_brief, got %q", d.SurfaceIn)
	}
	if d.Urgency != "today" {
		t.Errorf("expected Urgency=today, got %q", d.Urgency)
	}
}

func TestTiming_AtRisk_DeadlineFar_ThisWeek(t *testing.T) {
	tmr := defaultTimer(monday10am)
	deadline := monday10am.Add(10 * 24 * time.Hour)
	c := &commitment.Commitment{ID: "c-010", Deadline: &deadline}
	risk := commitment.RiskAssessment{Score: 45, Level: "at_risk"}

	d := tmr.Decide(c, risk, nil)

	// Deadline > 5 days, so rule 4 skips; score ≥ 40 triggers rule 5.
	if !d.ShouldSurface {
		t.Error("expected ShouldSurface=true for score ≥ 40")
	}
	if d.SurfaceIn != "this_week" {
		t.Errorf("expected SurfaceIn=this_week, got %q", d.SurfaceIn)
	}
}

func TestTiming_LowRisk_Wait(t *testing.T) {
	tmr := defaultTimer(monday10am)
	c := &commitment.Commitment{ID: "c-011"}
	risk := commitment.RiskAssessment{Score: 20, Level: "on_track"}

	d := tmr.Decide(c, risk, nil)

	if d.ShouldSurface {
		t.Error("expected ShouldSurface=false for low-risk commitment")
	}
	if d.SurfaceIn != "wait" {
		t.Errorf("expected SurfaceIn=wait, got %q", d.SurfaceIn)
	}
}

func TestTiming_NoHistory_ProcessesNormally(t *testing.T) {
	tmr := defaultTimer(monday10am)
	c := &commitment.Commitment{ID: "c-012"}
	risk := commitment.RiskAssessment{Score: 85, Level: "critical"}

	// Empty history — no cooldown to worry about.
	d := tmr.Decide(c, risk, []commitment.Nudge{})

	if !d.ShouldSurface {
		t.Error("expected ShouldSurface=true for critical risk with no history")
	}
	if d.SurfaceIn != "now" {
		t.Errorf("expected SurfaceIn=now, got %q", d.SurfaceIn)
	}
}

func TestTiming_MostRecentNudgePicked(t *testing.T) {
	// Multiple nudges for the same commitment — must pick the most recent one.
	older := monday10am.Add(-5 * 24 * time.Hour) // expired cooldown
	newer := monday10am.Add(-1 * 24 * time.Hour) // within cooldown

	tmr := defaultTimer(monday10am)
	c := &commitment.Commitment{ID: "c-013"}
	risk := commitment.RiskAssessment{Score: 50, Level: "at_risk"}

	history := []commitment.Nudge{
		{CommitmentID: "c-013", CreatedAt: older},
		{CommitmentID: "c-013", CreatedAt: newer},
	}
	d := tmr.Decide(c, risk, history)

	// newer is within cooldown, so must return wait.
	if d.ShouldSurface {
		t.Error("expected ShouldSurface=false — most recent nudge is within cooldown")
	}
	if d.SurfaceIn != "wait" {
		t.Errorf("expected SurfaceIn=wait, got %q", d.SurfaceIn)
	}
}
