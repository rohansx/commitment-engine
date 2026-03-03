package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"time"

	"github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
	"github.com/openai/openai-go/shared"
)

// OpenAIProvider calls the OpenAI API using function calling to enforce
// structured JSON output matching ClassificationResult.
type OpenAIProvider struct {
	client     *openai.Client
	model      string
	maxRetries int
}

// NewOpenAI creates an OpenAIProvider with the given API key and model.
// Use model "" to fall back to gpt-4o.
func NewOpenAI(apiKey, model string, maxRetries int) *OpenAIProvider {
	if model == "" {
		model = "gpt-4o"
	}
	if maxRetries <= 0 {
		maxRetries = 3
	}
	c := openai.NewClient(option.WithAPIKey(apiKey))
	return &OpenAIProvider{
		client:     &c,
		model:      model,
		maxRetries: maxRetries,
	}
}

// classifyFunction is the function definition that forces the model to return
// a ClassificationResult-shaped JSON object.
var classifyFunction = shared.FunctionDefinitionParam{
	Name:        "classify_commitment",
	Description: openai.String("Classify whether a message contains a commitment."),
	Parameters: shared.FunctionParameters{
		"type": "object",
		"properties": map[string]interface{}{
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
				"description": "Confidence score between 0.0 and 1.0.",
			},
			"statement": map[string]interface{}{
				"type":        "string",
				"description": "Normalized commitment text. Empty when is_commitment is false.",
			},
			"owner": map[string]interface{}{
				"type":        "string",
				"description": "Inferred owner (may be empty).",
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
		"required": []string{"is_commitment", "type", "confidence", "statement", "owner", "deadline", "reasoning", "rejection_reason"},
	},
}

// Classify calls the OpenAI API with function calling to return a structured
// ClassificationResult. Retries up to maxRetries times with exponential backoff.
func (p *OpenAIProvider) Classify(ctx context.Context, systemPrompt, content string) (ClassificationResult, error) {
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
	return ClassificationResult{}, fmt.Errorf("openai: classify failed after %d attempts: %w", p.maxRetries, lastErr)
}

func (p *OpenAIProvider) doClassify(ctx context.Context, systemPrompt, content string) (ClassificationResult, error) {
	resp, err := p.client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
		Model: p.model,
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.SystemMessage(systemPrompt),
			openai.UserMessage(content),
		},
		Tools: []openai.ChatCompletionToolParam{
			{Function: classifyFunction},
		},
		ToolChoice: openai.ChatCompletionToolChoiceOptionParamOfChatCompletionNamedToolChoice(
			openai.ChatCompletionNamedToolChoiceFunctionParam{Name: "classify_commitment"},
		),
		Temperature: openai.Float(0),
	})
	if err != nil {
		return ClassificationResult{}, fmt.Errorf("openai API call: %w", err)
	}

	if len(resp.Choices) == 0 {
		return ClassificationResult{}, fmt.Errorf("openai: empty choices")
	}

	choice := resp.Choices[0]
	if len(choice.Message.ToolCalls) == 0 {
		return ClassificationResult{}, fmt.Errorf("openai: no tool calls in response")
	}

	var result ClassificationResult
	if err := json.Unmarshal([]byte(choice.Message.ToolCalls[0].Function.Arguments), &result); err != nil {
		return ClassificationResult{}, fmt.Errorf("openai: unmarshal function args: %w", err)
	}
	return result, nil
}
