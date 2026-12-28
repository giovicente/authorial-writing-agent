package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/giovicente/authorial-writing-agent/internal/input"
	"github.com/giovicente/authorial-writing-agent/internal/llm"
	"github.com/giovicente/authorial-writing-agent/internal/output"
	"github.com/giovicente/authorial-writing-agent/internal/writer"
)

func main() {
	request, err := input.LoadDraftRequest(
		"examples/draft_request_002.json",
	)
	if err != nil {
		log.Fatal(err)
	}

	if strings.TrimSpace(os.Getenv("OPENAI_API_KEY")) == "" {
		log.Fatal("OPENAI_API_KEY is required")
	}

	model := strings.TrimSpace(os.Getenv("OPENAI_MODEL"))
	if model == "" {
		log.Fatal("OPENAI_MODEL is required")
	}

	uc := writer.GenerateDraftUseCase{
		Client:           llm.NewOpenAIClient(model),
		InstructionsPath: "prompts/writer.md",
		StylePath:        "style/STYLE.md",
		SamplePaths: []string{
			"corpus/article-005-swe-first-opportunity-in-2026.md",
			"corpus/article-006-leading-while-autistic.md",
		},
		TemplatePath: "prompts/writer.tmpl",
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Minute,
	)
	defer cancel()

	draft, err := uc.Execute(ctx, request)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(draft)
	outputPath, err := output.NextDraftPath("output")
	if err != nil {
		log.Fatal(err)
	}
	if err := output.SaveDraft(draft, outputPath); err != nil {
		log.Fatal(err)
	}
	fmt.Fprintln(os.Stderr, "Draft saved to", outputPath)
}
