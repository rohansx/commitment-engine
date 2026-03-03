package commitment

import (
	"context"
	"fmt"
	"strings"
	"sync"
)

// classifier is the internal interface the engine needs from the classifier package.
// Using an interface here avoids an import cycle since engine.go is in the root package.
type classifierIface interface {
	Classify(ctx context.Context, sig Signal) (*Commitment, error)
}

// linkerIface is the internal interface the engine needs from the linker package.
type linkerIface interface {
	Link(ctx context.Context, c *Commitment, signals []Signal, known []Commitment) []Evidence
}

// scorerIface is the internal interface the engine needs from the scorer package.
type scorerIface interface {
	Score(c *Commitment, evidence []Evidence, known []Commitment) RiskAssessment
}

// citationIface is the internal interface the engine needs from the citation package.
type citationIface interface {
	Compile(claims []string, evidence []Evidence) []Citation
}

// timerIface is the internal interface the engine needs from the timing package.
type timerIface interface {
	Decide(c *Commitment, risk RiskAssessment, history []Nudge) TimingDecision
}

// framerIface is the internal interface the engine needs from the framer package.
type framerIface interface {
	Frame(ctx context.Context, c *Commitment, risk RiskAssessment, timing TimingDecision, nc NudgeContext) []Nudge
}

// Engine orchestrates the full commitment-detection pipeline.
type Engine struct {
	config    Config
	classifier classifierIface
	linker    linkerIface
	scorer    scorerIface
	citation  citationIface
	timer     timerIface
	framer    framerIface
}

// EngineOption is a functional option for configuring the Engine.
type EngineOption func(*Engine)

// WithClassifier overrides the default classifier.
func WithClassifier(c classifierIface) EngineOption {
	return func(e *Engine) { e.classifier = c }
}

// WithLinker overrides the default linker.
func WithLinker(l linkerIface) EngineOption {
	return func(e *Engine) { e.linker = l }
}

// WithScorer overrides the default scorer.
func WithScorer(s scorerIface) EngineOption {
	return func(e *Engine) { e.scorer = s }
}

// WithCitation overrides the default citation compiler.
func WithCitation(c citationIface) EngineOption {
	return func(e *Engine) { e.citation = c }
}

// WithTimer overrides the default timer.
func WithTimer(t timerIface) EngineOption {
	return func(e *Engine) { e.timer = t }
}

// WithFramer overrides the default framer.
func WithFramer(f framerIface) EngineOption {
	return func(e *Engine) { e.framer = f }
}

// New creates an Engine. All component dependencies are required — use the
// package-level New() functions in each sub-package to create them.
func NewEngine(cfg Config, opts ...EngineOption) (*Engine, error) {
	if cfg.ConfidenceThreshold == 0 {
		cfg = DefaultConfig()
	}
	e := &Engine{config: cfg}
	for _, opt := range opts {
		opt(e)
	}
	if e.classifier == nil {
		return nil, fmt.Errorf("engine: classifier is required (use WithClassifier)")
	}
	if e.linker == nil {
		return nil, fmt.Errorf("engine: linker is required (use WithLinker)")
	}
	if e.scorer == nil {
		return nil, fmt.Errorf("engine: scorer is required (use WithScorer)")
	}
	if e.citation == nil {
		return nil, fmt.Errorf("engine: citation compiler is required (use WithCitation)")
	}
	if e.timer == nil {
		return nil, fmt.Errorf("engine: timer is required (use WithTimer)")
	}
	if e.framer == nil {
		return nil, fmt.Errorf("engine: framer is required (use WithFramer)")
	}
	return e, nil
}

// classifyResult bundles a classification result with its index and error.
type classifyResult struct {
	index      int
	commitment *Commitment
	err        error
}

// Process runs the full pipeline on a batch of signals and returns structured output.
//
// Flow:
//  1. Parallel classification — all signals classified concurrently
//  2. Routing — high-confidence commitments proceed; low-confidence go to ReviewQueue
//  3. Sequential per commitment: link → score → cite → time → frame
func (e *Engine) Process(ctx context.Context, batch Batch) (ProcessOutput, error) {
	out := ProcessOutput{
		NewCommitments:     []Commitment{},
		UpdatedCommitments: []Commitment{},
		RiskAlerts:         []RiskAssessment{},
		SuggestedNudges:    []Nudge{},
		BriefItems:         []BriefItem{},
		ReviewQueue:        []Commitment{},
	}

	if len(batch.Signals) == 0 {
		return out, nil
	}

	// Resolve effective thresholds (batch config overrides global)
	confThreshold := e.config.ConfidenceThreshold
	riskThreshold := e.config.RiskThreshold
	if batch.Config != nil {
		if batch.Config.ConfidenceThreshold != nil {
			confThreshold = *batch.Config.ConfidenceThreshold
		}
		if batch.Config.RiskThreshold != nil {
			riskThreshold = *batch.Config.RiskThreshold
		}
	}

	// --- Step 1: Parallel classification ---
	results := make([]classifyResult, len(batch.Signals))
	var wg sync.WaitGroup
	for i, sig := range batch.Signals {
		wg.Add(1)
		go func(i int, sig Signal) {
			defer wg.Done()
			c, err := e.classifier.Classify(ctx, sig)
			results[i] = classifyResult{index: i, commitment: c, err: err}
		}(i, sig)
	}
	wg.Wait()

	// --- Step 2: Route results ---
	var confirmed []*Commitment
	for _, r := range results {
		if r.err != nil {
			// Classification error — skip this signal but don't fail the batch
			continue
		}
		c := r.commitment
		if c == nil {
			continue
		}

		// Non-commitments and low-confidence → review queue
		isNone := string(c.Type) == "none" || c.Type == ""
		if isNone || c.Confidence < confThreshold {
			if !isNone {
				out.ReviewQueue = append(out.ReviewQueue, *c)
			}
			continue
		}

		confirmed = append(confirmed, c)
	}

	// --- Step 3: Pipeline per confirmed commitment ---
	for _, c := range confirmed {
		evidence := e.linker.Link(ctx, c, batch.Signals, batch.KnownCommitments)
		c.Evidence = evidence

		risk := e.scorer.Score(c, evidence, batch.KnownCommitments)
		c.Risk = &risk

		// Compile citations from risk factors
		c.Citations = e.citation.Compile(risk.Factors, evidence)
		risk.Citations = c.Citations

		timing := e.timer.Decide(c, risk, nil)

		if timing.ShouldSurface {
			nc := deriveNudgeContext(c.Owner, batch)
			nudges := e.framer.Frame(ctx, c, risk, timing, nc)
			out.SuggestedNudges = append(out.SuggestedNudges, nudges...)
		}

		// Route to appropriate output bucket
		if risk.Score >= riskThreshold {
			out.RiskAlerts = append(out.RiskAlerts, risk)
			out.BriefItems = append(out.BriefItems, BriefItem{
				CommitmentID: c.ID,
				Summary:      risk.Explanation,
				Priority:     riskToPriority(risk.Level),
				Citations:    c.Citations,
			})
		}

		// Check if this is a known commitment (update) or new
		isKnown := false
		for _, k := range batch.KnownCommitments {
			if k.ID == c.ID {
				isKnown = true
				break
			}
		}
		if isKnown {
			out.UpdatedCommitments = append(out.UpdatedCommitments, *c)
		} else {
			out.NewCommitments = append(out.NewCommitments, *c)
		}
	}

	return out, nil
}

// deriveNudgeContext builds a NudgeContext for a commitment owner by looking
// up the owner in batch.TeamMembers. Falls back to safe defaults when the
// owner is not found or relationship is unset.
func deriveNudgeContext(owner string, batch Batch) NudgeContext {
	nc := NudgeContext{
		Sender:       batch.Sender,
		Relationship: "peer", // safe default
		Channel:      "slack_dm",
	}
	ownerLower := strings.ToLower(owner)
	for _, tm := range batch.TeamMembers {
		if strings.ToLower(tm.Name) == ownerLower {
			if tm.Relationship != "" {
				nc.Relationship = tm.Relationship
			}
			break
		}
	}
	return nc
}

// riskToPriority maps a risk level to a brief item priority.
func riskToPriority(level string) string {
	switch level {
	case "critical":
		return "high"
	case "overdue":
		return "high"
	case "at_risk":
		return "medium"
	default:
		return "low"
	}
}
