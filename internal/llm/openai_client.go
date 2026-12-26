package llm

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/responses"
)

var _ Client = (*OpenAIClient)(nil)

type OpenAIClient struct {
	client openai.Client
	model  string
}

// NewOpenAIClient uses the SDK's default OPENAI_API_KEY configuration.
func NewOpenAIClient(model string) *OpenAIClient {
	return &OpenAIClient{client: openai.NewClient(), model: model}
}

func (c *OpenAIClient) Generate(
	ctx context.Context,
	prompt string,
) (string, error) {
	resp, err := c.client.Responses.New(ctx, responses.ResponseNewParams{
		Model: c.model,
		Store: openai.Bool(false),
		Input: responses.ResponseNewParamsInputUnion{OfString: openai.String(prompt)},
	})
	if err != nil {
		return "", fmt.Errorf("create OpenAI response: %w", err)
	}
	if resp == nil {
		return "", errors.New("empty OpenAI response")
	}
	if resp.Status != responses.ResponseStatusCompleted {
		if reason := resp.IncompleteDetails.Reason; reason != "" {
			return "", fmt.Errorf("OpenAI response %s: %s", resp.Status, reason)
		}
		if resp.Error.Message != "" {
			return "", fmt.Errorf("OpenAI response %s: %s", resp.Status, resp.Error.Message)
		}
		return "", fmt.Errorf("unexpected OpenAI response status %q", resp.Status)
	}

	draft := resp.OutputText()
	if strings.TrimSpace(draft) == "" {
		return "", errors.New("OpenAI response contains no draft text")
	}
	return draft, nil
}
