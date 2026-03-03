package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

// AnthropicProvider calls the Anthropic API using tool use to enforce
// structured JSON output matching ClassificationResult.
type AnthropicProvider struct {
	client     anthropic.Client
	model      string
	maxRetries int
}

// NewAnthropic creates an AnthropicProvider with the given API key and model.
// Use model "" to fall back to claude-opus-4-6.
func NewAnthropic(apiKey, model string, maxRetries int) *AnthropicProvider {
	if model == "" {
		model = "claude-opus-4-6"
	}
	if maxRetries <= 0 {
		maxRetries = 3
	}
	return &AnthropicProvider{
		client:     anthropic.NewClient(option.WithAPIKey(apiKey)),
		model:      model,
		maxRetries: maxRetries,
	}
}

// classifyTool is the tool definition that forces the model to return a
// ClassificationResult-shaped JSON object.
var classifyTool = anthropic.ToolUnionParamOfTool(
	anthropic.ToolInputSchemaParam{
		Properties: map[string]interface{}{
			"is_commitment": map[string]interface{}{
				"type":        "boolean",
				"description": "True if the message contains an explicit commitment.",
			},
			"type": map[string]interface{}{
				"type":        "string",
				"enum":        []string{"hard", "soft", "dependency", "deadline_change", "none"},
				"description": "The commitment type. Use 'none' when is_commitment is false.",
			},
			"confidence": map[string]interface{}{
				"type":        "number",
				"minimum":     0,
				"maximum":     1,
				"description": "Confidence score between 0.0 and 1.0.",
			},
			"statement": map[string]interface{}{
				"type":        "string",
				"description": "Normalized commitment text. Empty when is_commitment is false.",
			},
			"owner": map[string]interface{}{
				"type":        "string",
				"description": "Inferred owner (person who made the commitment). May be empty.",
			},
			"deadline": map[string]interface{}{
				"type":        "string",
				"description": "Deadline as ISO date (YYYY-MM-DD) or empty string if none.",
			},
			"reasoning": map[string]interface{}{
				"type":        "string",
				"description": "Brief explanation of the classification decision.",
			},
			"rejection_reason": map[string]interface{}{
				"type":        "string",
				"description": "Why the message was rejected. Empty when is_commitment is true.",
			},
		},
		Required: []string{"is_commitment", "type", "confidence", "statement", "owner", "deadline", "reasoning", "rejection_reason"},
	},
	"classify_commitment",
)

// Classify calls the Anthropic API, forcing a tool use response that matches
// ClassificationResult. Retries up to maxRetries times with exponential backoff.
func (p *AnthropicProvider) Classify(ctx context.Context, systemPrompt, content string) (ClassificationResult, error) {
	var lastErr error
	for attempt := 0; attempt < p.maxRetries; attempt++ {
		if attempt > 0 {
			delay := time.Duration(math.Pow(2, float64(attempt))) * 500 * time.Millisecond
			select {
			case <-ctx.Done():
				return ClassificationResult{}, ctx.Err()
			case <-time.After(delay):
			}
		}

		result, err := p.doClassify(ctx, systemPrompt, content)
		if err == nil {
			return result, nil
		}
		lastErr = err
	}
	return ClassificationResult{}, fmt.Errorf("anthropic: classify failed after %d attempts: %w", p.maxRetries, lastErr)
}

func (p *AnthropicProvider) doClassify(ctx context.Context, systemPrompt, content string) (ClassificationResult, error) {
	resp, err := p.client.Messages.New(ctx, anthropic.MessageNewParams{
		Model:     anthropic.Model(p.model),
		MaxTokens: 1024,
		System: []anthropic.TextBlockParam{
			{Text: systemPrompt},
		},
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(content)),
		},
		Tools:      []anthropic.ToolUnionParam{classifyTool},
		ToolChoice: anthropic.ToolChoiceParamOfTool("classify_commitment"),
	})
	if err != nil {
		return ClassificationResult{}, fmt.Errorf("anthropic API call: %w", err)
	}

	// Extract tool use block from response
	for _, block := range resp.Content {
		if block.Type == "tool_use" {
			var result ClassificationResult
			if err := json.Unmarshal(block.Input, &result); err != nil {
				return ClassificationResult{}, fmt.Errorf("anthropic: unmarshal tool input: %w", err)
			}
			return result, nil
		}
	}

	return ClassificationResult{}, fmt.Errorf("anthropic: no tool_use block in response")
}
