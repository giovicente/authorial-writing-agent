package main

import (
	"fmt"
	"log"

	"github.com/giovicente/authorial-writing-agent/internal/writer"
)

func main() {
	request, err := writer.LoadDraftRequest(
		"examples/draft_request_001.json",
	)
	if err != nil {
		log.Fatal(err)
	}

	if err := request.Validate(); err != nil {
		log.Fatal(err)
	}

	writingContext, err := writer.LoadWritingContext(
		request,
		"prompts/writer.md",
		"style/STYLE.md",
		[]string{
			"corpus/article-001-cloud.md",
			"corpus/article-004-favorite-clean-code-chapter.md",
		},
	)
	if err != nil {
		log.Fatal(err)
	}

	prompt, err := writer.BuildPrompt(
		writingContext,
		"prompts/writer.tmpl",
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(prompt)
}
