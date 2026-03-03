package classifier_test

import (
	"context"
	"testing"

	commitment "github.com/cosassistant/commitment-engine"
	"github.com/cosassistant/commitment-engine/classifier"
	"github.com/cosassistant/commitment-engine/llm"
)

// hardResult is a pre-built ClassificationResult for hard commitments.
func hardResult(statement string) llm.ClassificationResult {
	return llm.ClassificationResult{
		IsCommitment: true,
		Type:         "hard",
		Confidence:   0.95,
		Statement:    statement,
		Owner:        "alex",
		Deadline:     "2026-03-15",
		Reasoning:    "explicit deadline with first-person commitment verb",
	}
}

// softResult is a pre-built ClassificationResult for soft commitments.
func softResult(statement string) llm.ClassificationResult {
	return llm.ClassificationResult{
		IsCommitment: true,
		Type:         "soft",
		Confidence:   0.80,
		Statement:    statement,
		Reasoning:    "aspirational language with loose timeline",
	}
}

// depResult is a pre-built ClassificationResult for dependencies.
func depResult(statement string) llm.ClassificationResult {
	return llm.ClassificationResult{
		IsCommitment: true,
		Type:         "dependency",
		Confidence:   0.88,
		Statement:    statement,
		Reasoning:    "blocker signal detected",
	}
}

// rejectResult builds a rejection result.
func rejectResult(reason string) llm.ClassificationResult {
	return llm.ClassificationResult{
		IsCommitment:    false,
		Type:            "none",
		Confidence:      0.92,
		RejectionReason: reason,
		Reasoning:       reason,
	}
}

// newClassifier builds a classifier backed by the provided mock.
func newClassifier(mock *llm.MockProvider) classifier.Classifier {
	return classifier.New(classifier.Config{
		Provider:             mock,
		ConfidenceThreshold:  0.75,
		VerificationBandLow:  0.70,
		VerificationBandHigh: 0.90,
	})
}

func sig(content string) commitment.Signal {
	return commitment.Signal{
		ID:      "test-signal",
		Author:  "alex",
		Source:  "slack",
		Content: content,
	}
}

// TestClassifier_HardCommitments tests messages that should be classified as
// hard commitments.
func TestClassifier_HardCommitments(t *testing.T) {
	cases := []struct {
		name    string
		content string
		mockKey string
	}{
		{
			name:    "explicit ship by date",
			content: "I'll ship the payments API by March 15",
			mockKey: "payments API",
		},
		{
			name:    "we will with sprint deadline",
			content: "We'll have the TRD done by end of sprint",
			mockKey: "TRD done",
		},
		{
			name:    "ETA format",
			content: "ETA for the auth fix is Thursday",
			mockKey: "auth fix",
		},
		{
			name:    "deploying tonight",
			content: "Deploying the hotfix tonight at 9pm",
			mockKey: "hotfix tonight",
		},
		{
			name:    "PR by EOD",
			content: "I'll get you a PR by EOD",
			mockKey: "PR by EOD",
		},
		{
			name:    "will have the fix",
			content: "I will have the fix ready by Friday",
			mockKey: "fix ready",
		},
		{
			name:    "going to ship",
			content: "We're going to ship the dashboard by end of month",
			mockKey: "ship the dashboard",
		},
		{
			name:    "will deliver",
			content: "I'll deliver the report by Wednesday",
			mockKey: "deliver the report",
		},
		{
			name:    "shipping next sprint",
			content: "We'll be shipping the v2 API next sprint",
			mockKey: "v2 API",
		},
		{
			name:    "have docs by tomorrow",
			content: "I will have the docs updated by tomorrow morning",
			mockKey: "docs updated",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mock := llm.NewMock().WithResponse(tc.mockKey, hardResult(tc.content))
			c := newClassifier(mock)
			result, err := c.Classify(context.Background(), sig(tc.content))

			if err != nil {
				t.Fatalf("Classify error: %v", err)
			}
			if result.Type != commitment.CommitmentHard {
				t.Errorf("expected type=hard, got %q (confidence=%.2f, reasoning=%q)",
					result.Type, result.Confidence, result.Reasoning)
			}
			if result.Confidence < 0.75 {
				t.Errorf("expected confidence >= 0.75, got %.2f", result.Confidence)
			}
		})
	}
}

// TestClassifier_SoftCommitments tests aspirational / hedged commitments.
func TestClassifier_SoftCommitments(t *testing.T) {
	cases := []struct {
		name    string
		content string
		mockKey string
	}{
		{
			name:    "aiming for end of sprint",
			content: "We're aiming for end of sprint",
			mockKey: "aiming for",
		},
		{
			name:    "hoping to wrap up",
			content: "I'm hoping to wrap this up by Friday",
			mockKey: "hoping to wrap",
		},
		{
			name:    "should be able to ship",
			content: "We should be able to ship next week",
			mockKey: "should be able",
		},
		{
			name:    "targeting Q2",
			content: "We're targeting a Q2 release for this feature",
			mockKey: "targeting a Q2",
		},
		{
			name:    "planning to finish",
			content: "I'm planning to finish the migration by end of month",
			mockKey: "planning to finish",
		},
		{
			name:    "shooting for friday",
			content: "We're shooting for Friday but no guarantees",
			mockKey: "shooting for",
		},
		{
			name:    "expecting to have",
			content: "I'm expecting to have a working prototype by the demo",
			mockKey: "expecting to have",
		},
		{
			name:    "intending to release",
			content: "We're intending to release v2 in Q3",
			mockKey: "intending to release",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mock := llm.NewMock().WithResponse(tc.mockKey, softResult(tc.content))
			c := newClassifier(mock)
			result, err := c.Classify(context.Background(), sig(tc.content))

			if err != nil {
				t.Fatalf("Classify error: %v", err)
			}
			if result.Type != commitment.CommitmentSoft {
				t.Errorf("expected type=soft, got %q (confidence=%.2f)", result.Type, result.Confidence)
			}
		})
	}
}

// TestClassifier_Dependencies tests blocker signals.
func TestClassifier_Dependencies(t *testing.T) {
	cases := []struct {
		name    string
		content string
		mockKey string
	}{
		{
			name:    "blocked on auth team",
			content: "We're blocked on the auth team",
			mockKey: "blocked on the auth",
		},
		{
			name:    "waiting on design approval",
			content: "This is waiting on design approval",
			mockKey: "waiting on design",
		},
		{
			name:    "depends on API changes",
			content: "The mobile launch depends on the API changes from platform",
			mockKey: "depends on the API",
		},
		{
			name:    "blocked by infrastructure",
			content: "We're blocked by the infrastructure migration",
			mockKey: "infrastructure migration",
		},
		{
			name:    "waiting for security review",
			content: "We're waiting for the security review to complete before deploying",
			mockKey: "security review",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mock := llm.NewMock().WithResponse(tc.mockKey, depResult(tc.content))
			c := newClassifier(mock)
			result, err := c.Classify(context.Background(), sig(tc.content))

			if err != nil {
				t.Fatalf("Classify error: %v", err)
			}
			if result.Type != commitment.CommitmentDependency {
				t.Errorf("expected type=dependency, got %q", result.Type)
			}
		})
	}
}

// TestClassifier_DeadlineChanges tests deadline modification signals.
func TestClassifier_DeadlineChanges(t *testing.T) {
	cases := []struct {
		name    string
		content string
		mockKey string
	}{
		{
			name:    "pushed to march 22",
			content: "Actually, we pushed the launch to March 22",
			mockKey: "pushed the launch",
		},
		{
			name:    "moved deadline to next sprint",
			content: "Had to move the deadline to next sprint",
			mockKey: "move the deadline",
		},
		{
			name:    "slipped to q3",
			content: "The release slipped to Q3 unfortunately",
			mockKey: "slipped to Q3",
		},
		{
			name:    "new ETA",
			content: "New ETA for payments v2 is April 5th",
			mockKey: "New ETA",
		},
		{
			name:    "delaying to next month",
			content: "We're delaying the migration to next month",
			mockKey: "delaying the migration",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mock := llm.NewMock().WithResponse(tc.mockKey, llm.ClassificationResult{
				IsCommitment: true,
				Type:         "deadline_change",
				Confidence:   0.88,
				Statement:    tc.content,
				Reasoning:    "deadline modification detected",
			})
			c := newClassifier(mock)
			result, err := c.Classify(context.Background(), sig(tc.content))

			if err != nil {
				t.Fatalf("Classify error: %v", err)
			}
			if result.Type != commitment.CommitmentDeadlineChange {
				t.Errorf("expected type=deadline_change, got %q", result.Type)
			}
		})
	}
}

// TestClassifier_SarcasmRejection tests that sarcastic messages are rejected.
func TestClassifier_SarcasmRejection(t *testing.T) {
	cases := []struct {
		name    string
		content string
	}{
		{
			name:    "rewrite codebase with eye-roll emoji",
			content: "Sure, I'll just rewrite the entire codebase by tomorrow 🙄",
		},
		{
			name:    "yeah right",
			content: "Yeah right, like we'll ship this in a day",
		},
		{
			name:    "obvious sarcasm with emoji",
			content: "Oh definitely, we'll have this done by morning 🙄",
		},
		{
			name:    "sure ill just emoji",
			content: "Sure I'll just fix 200 bugs by Friday 🙄",
		},
		{
			name:    "sure with sarcasm pattern",
			content: "Sure, I'll just rebuild the entire platform this sprint",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Sarcasm should be caught by rules, no LLM call needed.
			mock := llm.NewMock()
			// Set fallback to hard commitment — if rules don't catch it, test fails.
			mock.Fallback = hardResult(tc.content)

			c := newClassifier(mock)
			result, err := c.Classify(context.Background(), sig(tc.content))

			if err != nil {
				t.Fatalf("Classify error: %v", err)
			}
			// Sarcasm should not be classified as a real commitment
			if result.Type == commitment.CommitmentHard || result.Type == commitment.CommitmentSoft {
				t.Errorf("sarcasm should not be classified as %q (confidence=%.2f, reasoning=%q)",
					result.Type, result.Confidence, result.Reasoning)
			}
		})
	}
}

// TestClassifier_HedgingRejection tests that heavily hedged messages are
// not classified as real commitments.
func TestClassifier_HedgingRejection(t *testing.T) {
	cases := []struct {
		name    string
		content string
	}{
		{
			name:    "try to if time",
			content: "I'll try to get to it if I have time",
		},
		{
			name:    "maybe next week",
			content: "Maybe I can look at it sometime next week",
		},
		{
			name:    "possibly could",
			content: "I possibly could look into that at some point",
		},
		{
			name:    "might get to it",
			content: "I might get to it eventually",
		},
		{
			name:    "whenever i get around",
			content: "I'll get around to it whenever I have bandwidth",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mock := llm.NewMock().WithResponse("", rejectResult("hedging"))
			mock.Fallback = rejectResult("hedging: vague or conditional language")

			c := newClassifier(mock)
			result, err := c.Classify(context.Background(), sig(tc.content))

			if err != nil {
				t.Fatalf("Classify error: %v", err)
			}
			if result.Confidence >= 0.90 && (result.Type == commitment.CommitmentHard) {
				t.Errorf("hedged message should not be a high-confidence hard commitment; got confidence=%.2f", result.Confidence)
			}
		})
	}
}

// TestClassifier_QuestionRejection tests that questions and requests are rejected.
func TestClassifier_QuestionRejection(t *testing.T) {
	cases := []struct {
		name    string
		content string
	}{
		{
			name:    "can we by friday",
			content: "Can we get this done by Friday?",
		},
		{
			name:    "could you review",
			content: "Could you review the PR today?",
		},
		{
			name:    "would you be able",
			content: "Would you be able to finish the auth module this week?",
		},
		{
			name:    "will someone fix",
			content: "Will someone fix the production bug by EOD?",
		},
		{
			name:    "can you deploy",
			content: "Can you deploy the hotfix before the meeting?",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Questions should be caught by rules; mock returns hard commitment
			// to ensure rules are doing the work.
			mock := llm.NewMock()
			mock.Fallback = hardResult(tc.content)

			c := newClassifier(mock)
			result, err := c.Classify(context.Background(), sig(tc.content))

			if err != nil {
				t.Fatalf("Classify error: %v", err)
			}
			if result.Type == commitment.CommitmentHard {
				t.Errorf("question should not be classified as hard commitment (content=%q)", tc.content)
			}
		})
	}
}

// TestClassifier_PastTenseRejection tests that past-tense descriptions are rejected.
func TestClassifier_PastTenseRejection(t *testing.T) {
	cases := []struct {
		name    string
		content string
	}{
		{
			name:    "shipped yesterday",
			content: "I shipped that fix yesterday",
		},
		{
			name:    "deployed last night",
			content: "We deployed the update last night",
		},
		{
			name:    "completed last week",
			content: "The migration was completed last week",
		},
		{
			name:    "just fixed",
			content: "I just fixed the bug in the auth module",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mock := llm.NewMock()
			mock.Fallback = hardResult(tc.content)

			c := newClassifier(mock)
			result, err := c.Classify(context.Background(), sig(tc.content))

			if err != nil {
				t.Fatalf("Classify error: %v", err)
			}
			if result.Type == commitment.CommitmentHard {
				t.Errorf("past-tense message should not be a hard commitment (content=%q)", tc.content)
			}
		})
	}
}

// TestClassifier_ConditionalRejection tests that conditional statements are
// not classified as hard commitments.
func TestClassifier_ConditionalRejection(t *testing.T) {
	cases := []struct {
		name    string
		content string
	}{
		{
			name:    "if api stable",
			content: "If the API is stable, we could launch next week",
		},
		{
			name:    "assuming design approves",
			content: "Assuming design approves, we'll ship Q2",
		},
		{
			name:    "once auth done",
			content: "Once the auth module is done, we can deploy",
		},
		{
			name:    "depending on review",
			content: "Depending on the code review, we might ship this sprint",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mock := llm.NewMock()
			mock.Fallback = rejectResult("conditional statement")

			c := newClassifier(mock)
			result, err := c.Classify(context.Background(), sig(tc.content))

			if err != nil {
				t.Fatalf("Classify error: %v", err)
			}
			// Conditionals should not be high-confidence hard commitments
			if result.Type == commitment.CommitmentHard && result.Confidence >= 0.90 {
				t.Errorf("conditional should not be a high-confidence hard commitment (content=%q)", tc.content)
			}
		})
	}
}

// TestClassifier_VagueAspirationRejection tests that vague aspirations without
// deadlines are not classified as commitments.
func TestClassifier_VagueAspirationRejection(t *testing.T) {
	cases := []struct {
		name    string
		content string
	}{
		{
			name:    "should probably refactor",
			content: "We should probably look at the caching layer",
		},
		{
			name:    "would be good to",
			content: "It would be good to clean up that tech debt",
		},
		{
			name:    "might want to",
			content: "We might want to revisit the architecture at some point",
		},
		{
			name:    "look into eventually",
			content: "Someone should look into optimizing the queries eventually",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mock := llm.NewMock()
			mock.Fallback = rejectResult("vague aspiration")

			c := newClassifier(mock)
			result, err := c.Classify(context.Background(), sig(tc.content))

			if err != nil {
				t.Fatalf("Classify error: %v", err)
			}
			if result.Type == commitment.CommitmentHard && result.Confidence >= 0.85 {
				t.Errorf("vague aspiration should not be a high-confidence hard commitment (content=%q, confidence=%.2f)", tc.content, result.Confidence)
			}
		})
	}
}

// TestClassifier_LowConfidenceRouting tests that low-confidence results land
// in StatusDetected with confidence below threshold.
func TestClassifier_LowConfidenceRouting(t *testing.T) {
	mock := llm.NewMock().WithResponse("ambiguous", llm.ClassificationResult{
		IsCommitment: true,
		Type:         "hard",
		Confidence:   0.50, // Below threshold
		Statement:    "ambiguous statement",
		Reasoning:    "unclear commitment language",
	})

	c := newClassifier(mock)
	result, err := c.Classify(context.Background(), sig("ambiguous statement about the deadline"))

	if err != nil {
		t.Fatalf("Classify error: %v", err)
	}
	// Should still return a result but with low confidence
	if result.Confidence >= 0.75 {
		t.Errorf("expected low confidence result, got %.2f", result.Confidence)
	}
}

// TestRules_DateExtraction tests that rule-based date patterns are correctly extracted.
func TestRules_DateExtraction(t *testing.T) {
	cases := []struct {
		content  string
		wantDate bool
	}{
		{"I'll ship by March 15", true},
		{"Deploying by Friday EOD", true},
		{"ETA March 20th", true},
		{"Will be done by end of sprint", true},
		{"I'll get to it sometime", false},
		{"We should probably do this", false},
	}

	for _, tc := range cases {
		t.Run(tc.content, func(t *testing.T) {
			result := classifier.Analyze(tc.content)
			if tc.wantDate && result.ExtractedDate == "" {
				t.Errorf("expected date to be extracted from %q, got none", tc.content)
			}
			if !tc.wantDate && result.ExtractedDate != "" {
				t.Errorf("expected no date from %q, got %q", tc.content, result.ExtractedDate)
			}
		})
	}
}

// TestRules_SarcasmDetection tests the rule-level sarcasm flag.
func TestRules_SarcasmDetection(t *testing.T) {
	cases := []struct {
		content     string
		wantSarcasm bool
	}{
		{"Sure, I'll just rewrite the entire codebase by tomorrow 🙄", true},
		{"I'll ship the auth fix by Friday 🙄", true},
		{"Yeah right, like we'll finish this today", true},
		{"I'll ship the auth module by Thursday", false},
		{"We're deploying the hotfix tonight", false},
	}

	for _, tc := range cases {
		t.Run(tc.content, func(t *testing.T) {
			result := classifier.Analyze(tc.content)
			if tc.wantSarcasm != result.IsSarcasm {
				t.Errorf("sarcasm=%v expected for %q, got %v (score=%.2f)", tc.wantSarcasm, tc.content, result.IsSarcasm, result.Score)
			}
		})
	}
}
