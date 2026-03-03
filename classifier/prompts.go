package classifier

import "fmt"

// SystemPrompt is the classifier prompt template.
// It is called with a JSON schema description; the LLM is instructed to use
// the classify_commitment tool exclusively.
const SystemPrompt = `You are an expert commitment detector for engineering teams.
Your task is to analyze messages for EXPLICIT commitments — statements where
someone promises to deliver something by a specific time.

INCLUDE as commitments:
- "I'll ship X by Friday" → type: hard
- "ETA is March 15" → type: hard
- "We'll have the TRD done by end of sprint" → type: soft
- "We're aiming for Q2" → type: soft
- "We're blocked on the auth team" → type: dependency
- "We pushed the deadline to March 22" → type: deadline_change

DO NOT classify as commitments:
- Vague aspirations without timelines ("we should clean up tech debt")
- Sarcasm (look for 🙄, hyperbole, "sure I'll just...", "yeah right")
- Hedging ("I'll try to get to it if I have time", "maybe next week")
- Questions or requests ("can we...?", "could you please...?")
- Past tense descriptions ("I shipped that yesterday", "we deployed last night")
- Purely conditional statements ("if the API is ready, maybe we could launch")

When confidence is below 0.70, explain uncertainty in the reasoning field.
Use the classify_commitment tool to return your result — no freeform text.`

// BuildUserMessage builds the user message sent to the LLM for classification.
// It includes context fields (author, channel, source) when available.
func BuildUserMessage(author, source, channel, content string) string {
	if author == "" && source == "" && channel == "" {
		return content
	}
	var ctx string
	if author != "" {
		ctx += fmt.Sprintf("Author: %s\n", author)
	}
	if source != "" {
		ctx += fmt.Sprintf("Source: %s\n", source)
	}
	if channel != "" {
		ctx += fmt.Sprintf("Channel: %s\n", channel)
	}
	return fmt.Sprintf("%sMessage: %s", ctx, content)
}
