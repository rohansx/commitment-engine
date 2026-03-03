package classifier

import (
	"regexp"
	"strings"
	"unicode"
)

// RuleResult holds the output of the rule-based analysis pass.
type RuleResult struct {
	Score         float64 // 0.0-1.0 initial commitment likelihood
	Confidence    float64 // 0.0-1.0 confidence in the rule verdict
	IsSarcasm     bool
	IsPastTense   bool
	IsQuestion    bool
	IsConditional bool
	IsNegation    bool
	IsHedging     bool
	IsVague       bool
	ExtractedDate string // ISO-like date string if found
	NeedsLLM      bool   // Rule is not certain enough to skip LLM
}

// Compiled patterns — initialised once at startup.
var (
	// Hard commitment triggers
	hardCommitPatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)\b(i'll|i will|we'll|we will)\b`),
		regexp.MustCompile(`(?i)\b(going to|gonna)\b`),
		regexp.MustCompile(`(?i)\b(will have|will ship|will deploy|will release|will deliver|will send|will complete|will finish)\b`),
		regexp.MustCompile(`(?i)\bETA\b`),
		regexp.MustCompile(`(?i)\b(shipping|deploying|releasing|delivering)\b.{0,40}\b(tonight|today|tomorrow|by|this)\b`),
	}

	// Soft commitment / aspirational patterns
	softCommitPatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)\b(aiming|hoping|planning|intending|expecting)\b`),
		regexp.MustCompile(`(?i)\bshould be able to\b`),
		regexp.MustCompile(`(?i)\bshould (have|ship|deploy|finish|complete)\b`),
		regexp.MustCompile(`(?i)\b(targeting|shooting for)\b`),
	}

	// Dependency / blocker patterns
	dependencyPatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)\b(blocked on|waiting on|waiting for|depends on|dependent on)\b`),
		regexp.MustCompile(`(?i)\bblocked\b`),
		regexp.MustCompile(`(?i)\b(need|needs|needs to) (to )?be (done|ready|completed|fixed|merged|deployed|approved) (first|before)\b`),
	}

	// Deadline change patterns
	deadlineChangePatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)\b(pushed|moved|shifting|slip(ped|ping)?|delay(ed|ing)?)\b.{0,50}\b(deadline|date|timeline|sprint|launch|ship)\b`),
		regexp.MustCompile(`(?i)\b(actually|update|correction)[,.]?\b.{0,50}\b(moving|pushing|slipping|delaying)\b`),
		regexp.MustCompile(`(?i)\bnew (deadline|date|ETA|target)\b`),
	}

	// Sarcasm markers
	sarcasmPatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)\bjust (rewrite|rebuild|redo|redo|refactor).{0,50}(by|before|tonight|today|tomorrow)`),
		regexp.MustCompile(`(?i)\byeah right\b`),
		regexp.MustCompile(`(?i)\bsure,? (i'?ll?|we'?ll?)\b`),
		regexp.MustCompile(`(?i)\bobviously\b.{0,30}(by|before)`),
	}
	sarcasmEmoji = []string{"🙄", "😒", "😏", "🤦"}

	// Negation patterns
	negationPatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)\bwill not\b`),
		regexp.MustCompile(`(?i)\bwon't\b`),
		regexp.MustCompile(`(?i)\bnot going to\b`),
		regexp.MustCompile(`(?i)\bcan't\b.{0,20}\b(do|ship|deploy|finish|complete)\b`),
	}

	// Question / directive patterns (not a commitment)
	questionPatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)\b(can|could|would|will|shall|should)\s+(we|you|someone|somebody)\b`),
		regexp.MustCompile(`\?$`),
		regexp.MustCompile(`(?i)^(can|could|would|please|kindly)\b`),
	}

	// Past tense patterns (completed action, not future commitment)
	pastTensePatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)\b(shipped|deployed|released|delivered|completed|fixed|merged|pushed|published|launched)\b`),
		regexp.MustCompile(`(?i)\b(yesterday|last (week|night|monday|tuesday|wednesday|thursday|friday|weekend|sprint|month))\b`),
		regexp.MustCompile(`(?i)\bjust (shipped|deployed|released|delivered|completed|fixed|merged|pushed)\b`),
	}

	// Conditional patterns
	conditionalPatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)^if\b`),
		regexp.MustCompile(`(?i)\bif .{3,50},\s*(then\s*)?(i'?ll?|we'?ll?)\b`),
		regexp.MustCompile(`(?i)\bassuming\b`),
		regexp.MustCompile(`(?i)\bonce .{3,50}(is|are) (done|ready|complete|finished|approved|merged)\b`),
		regexp.MustCompile(`(?i)\b(provided|given) that\b`),
		regexp.MustCompile(`(?i)\bdepending on\b`),
	}

	// Hedging patterns
	hedgePatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)\b(try to|try and|try my best)\b`),
		regexp.MustCompile(`(?i)\b(if (i have|we have|there'?s?) time)\b`),
		regexp.MustCompile(`(?i)\b(maybe|perhaps|possibly|might|could)\b`),
		regexp.MustCompile(`(?i)\b(sometime|at some point|eventually|whenever)\b`),
	}

	// Vague aspiration patterns (not a real commitment)
	vaguePatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)\b(would be good|would be nice|would be great|should probably|might want to|could look at|look into)\b`),
		regexp.MustCompile(`(?i)\b(tech debt|clean up|refactor)\b.{0,50}(someday|eventually|sometime|later)\b`),
	}

	// Date extraction patterns
	datePatterns = []*regexp.Regexp{
		// "by March 15", "by March 15th"
		regexp.MustCompile(`(?i)\bby\s+(january|february|march|april|may|june|july|august|september|october|november|december)\s+(\d{1,2})(st|nd|rd|th)?\b`),
		// "by 2026-03-15"
		regexp.MustCompile(`\b(\d{4}-\d{2}-\d{2})\b`),
		// "ETA March 15", "ETA March 15th"
		regexp.MustCompile(`(?i)\bETA\s+(january|february|march|april|may|june|july|august|september|october|november|december)\s+(\d{1,2})(st|nd|rd|th)?\b`),
		// Relative: "by Friday", "by EOD", "by end of sprint", "by end of week"
		regexp.MustCompile(`(?i)\bby\s+(monday|tuesday|wednesday|thursday|friday|saturday|sunday|EOD|EOM|end of (sprint|week|month|quarter|day)|tonight|tomorrow)\b`),
		// "next week", "next sprint", "Q1", "Q2", etc.
		regexp.MustCompile(`(?i)\b(next (week|sprint|month|quarter)|Q[1-4]\b|end of (sprint|quarter|year))\b`),
	}

	// Hyperbole patterns (often sarcastic)
	hyperbolePatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)\b(entire|whole)\s+(codebase|system|platform|backend|frontend|app|project)\b`),
		regexp.MustCompile(`(?i)\b(instantly|immediately|in (a|one) day|in an hour|by end of today)\b.{0,40}(entire|rewrite|rebuild)\b`),
	}
)

// Analyze performs rule-based analysis of the signal content.
// Returns a RuleResult summarising what was found without making an LLM call.
func Analyze(content string) RuleResult {
	r := RuleResult{}

	// --- Rejection checks first (fast path) ---

	// Questions
	for _, p := range questionPatterns {
		if p.MatchString(content) {
			r.IsQuestion = true
			r.Score = 0
			r.Confidence = 0.90
			return r
		}
	}

	// Past tense
	pastScore := 0
	for _, p := range pastTensePatterns {
		if p.MatchString(content) {
			pastScore++
		}
	}
	if pastScore >= 2 {
		r.IsPastTense = true
		r.Score = 0
		r.Confidence = 0.88
		return r
	}

	// Negation
	for _, p := range negationPatterns {
		if p.MatchString(content) {
			r.IsNegation = true
			r.Score = 0
			r.Confidence = 0.88
			return r
		}
	}

	// Sarcasm — emoji or pattern
	for _, e := range sarcasmEmoji {
		if strings.Contains(content, e) {
			r.IsSarcasm = true
			r.Score = 0
			r.Confidence = 0.93
			return r
		}
	}
	sarcasmHits := 0
	for _, p := range sarcasmPatterns {
		if p.MatchString(content) {
			sarcasmHits++
		}
	}
	if sarcasmHits > 0 {
		for _, p := range hyperbolePatterns {
			if p.MatchString(content) {
				sarcasmHits++
			}
		}
	}
	if sarcasmHits >= 1 {
		r.IsSarcasm = true
		r.Score = 0
		r.Confidence = 0.92
		return r
	}

	// Conditional
	for _, p := range conditionalPatterns {
		if p.MatchString(content) {
			r.IsConditional = true
			r.Score = 0.1
			r.Confidence = 0.82
			r.NeedsLLM = true // Conditionals are nuanced; confirm with LLM
			return r
		}
	}

	// Hedging (reduces commitment score but doesn't immediately reject)
	hedgeHits := 0
	for _, p := range hedgePatterns {
		if p.MatchString(content) {
			hedgeHits++
		}
	}
	if hedgeHits > 0 {
		r.IsHedging = true
	}

	// Vague aspiration
	for _, p := range vaguePatterns {
		if p.MatchString(content) {
			r.IsVague = true
			r.Score = 0.05
			r.Confidence = 0.80
			return r
		}
	}

	// --- Positive commitment detection ---

	// Date extraction (increases confidence if found)
	for _, p := range datePatterns {
		if m := p.FindString(content); m != "" {
			r.ExtractedDate = strings.TrimSpace(m)
			break
		}
	}

	// Hard commitment check
	hardHits := 0
	for _, p := range hardCommitPatterns {
		if p.MatchString(content) {
			hardHits++
		}
	}

	// Soft commitment check
	softHits := 0
	for _, p := range softCommitPatterns {
		if p.MatchString(content) {
			softHits++
		}
	}

	// Dependency check
	depHits := 0
	for _, p := range dependencyPatterns {
		if p.MatchString(content) {
			depHits++
		}
	}

	// Deadline change check
	dlHits := 0
	for _, p := range deadlineChangePatterns {
		if p.MatchString(content) {
			dlHits++
		}
	}

	hasDate := r.ExtractedDate != ""

	switch {
	case dlHits >= 1:
		r.Score = 0.80
		r.Confidence = 0.75
		r.NeedsLLM = true

	case depHits >= 1:
		r.Score = 0.75
		r.Confidence = 0.78
		r.NeedsLLM = true

	case hardHits >= 2 && hasDate:
		// Very strong hard commitment signal
		r.Score = 0.95
		r.Confidence = 0.92
		if r.IsHedging {
			r.Score = 0.60
			r.Confidence = 0.70
			r.NeedsLLM = true
		}

	case hardHits >= 1 && hasDate:
		r.Score = 0.88
		r.Confidence = 0.85
		r.NeedsLLM = r.IsHedging

	case hardHits >= 1:
		// Commitment keyword without explicit date
		r.Score = 0.65
		r.Confidence = 0.65
		r.NeedsLLM = true

	case softHits >= 1 && hasDate:
		r.Score = 0.70
		r.Confidence = 0.72
		r.NeedsLLM = true

	case softHits >= 1:
		r.Score = 0.50
		r.Confidence = 0.60
		r.NeedsLLM = true

	default:
		// No recognizable pattern
		r.Score = 0.15
		r.Confidence = 0.70
		r.NeedsLLM = true
	}

	// Hedging dampens score
	if r.IsHedging && r.Score > 0.3 {
		r.Score *= 0.6
		r.Confidence *= 0.85
	}

	return r
}

// containsUpperCase returns true if the string has any uppercase rune.
// Used in hyperbole detection helpers.
func containsUpperCase(s string) bool {
	for _, r := range s {
		if unicode.IsUpper(r) {
			return true
		}
	}
	return false
}
