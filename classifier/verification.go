package classifier

import (
	"context"
	"fmt"
	"strings"

	"github.com/cosassistant/commitment-engine/llm"
)

// verificationSystemPrompt is used for the follow-up pass on mid-confidence
// results (70-90% confidence band).
const verificationSystemPrompt = `You are reviewing a previous commitment classification.
The first-pass classifier was uncertain. Your task is to confirm or correct the
classification by looking at the FULL MESSAGE again with fresh eyes.

Apply these rules strictly:
- Sarcasm markers (🙄 emoji, "just rewrite", "sure I'll just", "yeah right") = NOT a commitment.
- Hedged future ("I'll try if I have time", "maybe next week") = NOT a commitment.
- Past tense ("I shipped it", "we deployed last night") = NOT a commitment.
- Question or request ("can we get this done?") = NOT a commitment.
- Vague aspiration without a deadline = NOT a commitment.

Return a classification using the classify_commitment tool.`

// verifier handles the follow-up LLM call for mid-confidence results.
type verifier struct {
	provider llm.Provider
}

// verify re-classifies a mid-confidence result with a targeted second prompt.
// It returns the result with the higher confidence.
func (v *verifier) verify(ctx context.Context, content string, first llm.ClassificationResult) llm.ClassificationResult {
	// Build a verification prompt that includes the first result so the model
	// can confirm or correct it.
	verifyContent := fmt.Sprintf(
		"Original message: %s\n\nFirst-pass result:\n- is_commitment: %v\n- type: %s\n- confidence: %.2f\n- reasoning: %s\n\nPlease re-evaluate.",
		content,
		first.IsCommitment,
		first.Type,
		first.Confidence,
		first.Reasoning,
	)

	second, err := v.provider.Classify(ctx, verificationSystemPrompt, verifyContent)
	if err != nil {
		// On error, return the original first-pass result
		return first
	}

	// Return the result with higher confidence
	if second.Confidence > first.Confidence {
		return second
	}

	// If the two passes disagree and confidence is similar, lower confidence
	// to signal the ambiguity to the caller.
	if first.IsCommitment != second.IsCommitment {
		first.Confidence = (first.Confidence + second.Confidence) / 2
		if !strings.Contains(first.Reasoning, second.Reasoning) {
			first.Reasoning = first.Reasoning + " (Verification pass disagreed: " + second.Reasoning + ")"
		}
	}

	return first
}
