package writer_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/giovicente/authorial-writing-agent/internal/input"
	"github.com/giovicente/authorial-writing-agent/internal/llm"
	"github.com/giovicente/authorial-writing-agent/internal/output"
	"github.com/giovicente/authorial-writing-agent/internal/writer"
)

func TestWriterEndToEnd(t *testing.T) {
	root := filepath.Join("..", "..")
	request, err := input.LoadDraftRequest(filepath.Join(root, "examples", "draft_request_001.json"))
	if err != nil {
		t.Fatal(err)
	}

	const want = "# Technical debt\n\nWhen should we revisit a shortcut?\n\n- Agree on a deadline.\n"
	uc := writer.GenerateDraftUseCase{
		Client:           llm.FakeClient{Response: want},
		InstructionsPath: filepath.Join(root, "prompts", "writer.md"),
		StylePath:        filepath.Join(root, "style", "STYLE.md"),
		SamplePaths: []string{
			filepath.Join(root, "corpus", "article-001-cloud.md"),
			filepath.Join(root, "corpus", "article-004-favorite-clean-code-chapter.md"),
		},
		TemplatePath: filepath.Join(root, "prompts", "writer.tmpl"),
	}

	draft, err := uc.Execute(t.Context(), request)
	if err != nil {
		t.Fatal(err)
	}
	if draft != want {
		t.Fatalf("generated draft = %q, want %q", draft, want)
	}

	outputDir := filepath.Join(t.TempDir(), "output")
	outputPath, err := output.NextDraftPath(outputDir)
	if err != nil {
		t.Fatal(err)
	}
	wantPath := filepath.Join(outputDir, "draft-001.md")
	if outputPath != wantPath {
		t.Fatalf("output path = %q, want %q", outputPath, wantPath)
	}
	if err := output.SaveDraft(draft, outputPath); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(wantPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != want {
		t.Fatalf("saved Markdown = %q, want %q", data, want)
	}
}
