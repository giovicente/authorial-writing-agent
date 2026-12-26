package writer

import (
	"context"
	"fmt"

	"github.com/giovicente/authorial-writing-agent/internal/article"
	"github.com/giovicente/authorial-writing-agent/internal/llm"
	"github.com/giovicente/authorial-writing-agent/internal/prompt"
)

type GenerateDraftUseCase struct {
	Client           llm.Client
	InstructionsPath string
	StylePath        string
	SamplePaths      []string
	TemplatePath     string
}

func (uc GenerateDraftUseCase) Execute(
	ctx context.Context,
	request article.DraftRequest,
) (string, error) {
	if err := request.Validate(); err != nil {
		return "", fmt.Errorf("validate draft request: %w", err)
	}

	writingContext, err := prompt.LoadWritingContext(request, uc.InstructionsPath, uc.StylePath, uc.SamplePaths)
	if err != nil {
		return "", fmt.Errorf("load writing context: %w", err)
	}

	renderedPrompt, err := prompt.BuildPrompt(writingContext, uc.TemplatePath)
	if err != nil {
		return "", fmt.Errorf("build prompt: %w", err)
	}

	draft, err := uc.Client.Generate(ctx, renderedPrompt)
	if err != nil {
		return "", fmt.Errorf("generate draft: %w", err)
	}
	return draft, nil
}
