package main

import (
	"context"
	"fmt"
	"log"

	"github.com/giovicente/authorial-writing-agent/internal/llm"
	"github.com/giovicente/authorial-writing-agent/internal/writer"
)

func main() {
	request, err := writer.LoadDraftRequest(
		"examples/draft_request_001.json",
	)
	if err != nil {
		log.Fatal(err)
	}

	uc := writer.GenerateDraftUseCase{
		Client: llm.FakeClient{
			Response: "# Quando vamos pagar essa dívida técnica?\n\nToda vez que aceitamos um atalho para cumprir um prazo, vale combinar com o time quando vamos voltar ao código e quem vai cuidar disso.",
		},
		InstructionsPath: "prompts/writer.md",
		StylePath:        "style/STYLE.md",
		SamplePaths: []string{
			"corpus/article-001-cloud.md",
			"corpus/article-004-favorite-clean-code-chapter.md",
		},
		TemplatePath: "prompts/writer.tmpl",
	}

	draft, err := uc.Execute(context.Background(), request)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(draft)
}
