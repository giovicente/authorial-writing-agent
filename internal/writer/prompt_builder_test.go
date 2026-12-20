package writer

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"text/template"

	"github.com/giovicente/authorial-writing-agent/internal/article"
)

func TestBuildPrompt(t *testing.T) {
	ctx := WritingContext{
		Instructions: "Write a draft",
		Style:        "Use short sentences",
		Request: article.DraftRequest{
			Topic: "Technical debt", Thesis: "Debt has trade-offs",
			Context: []string{"Deadlines"}, Notes: []string{"Costs & benefits"},
			Format: "article", Language: "en-US",
		},
	}
	for _, tt := range []struct {
		name    string
		samples []string
	}{
		{"all fields", []string{"Example"}},
		{"multiple samples in input order", []string{"Zulu", "Alpha"}},
		{"empty samples", []string{}},
		{"nil samples", nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			input := ctx
			input.Samples = tt.samples
			checkWriterPrompt(t, input)
		})
	}
}

func checkWriterPrompt(t *testing.T, ctx WritingContext) {
	t.Helper()
	prompt, err := BuildPrompt(ctx, "../../prompts/writer.tmpl")
	if err != nil {
		t.Fatal(err)
	}
	remaining := strings.ReplaceAll(prompt, "\r\n", "\n")
	for _, tag := range []string{"<sample>", "</sample>"} {
		if count := strings.Count(prompt, tag); count != len(ctx.Samples) {
			t.Fatalf("expected %d occurrences of %s, got %d", len(ctx.Samples), tag, count)
		}
	}
	parts := []string{ctx.Instructions, ctx.Style, "# Writing Samples"}
	for _, sample := range ctx.Samples {
		parts = append(parts, "<sample>\n"+sample+"\n</sample>")
	}
	parts = append(parts, "# Current Writing Request",
		"## Topic\nTechnical debt", "## Thesis\nDebt has trade-offs",
		"- Deadlines", "- Costs & benefits", "## Desired Format\narticle", "## Desired Language\nen-US",
	)
	for _, part := range parts {
		_, rest, found := strings.Cut(remaining, part)
		if !found {
			t.Fatalf("missing or misplaced %q in prompt:\n%s", part, prompt)
		}
		remaining = rest
	}
}

func TestBuildPromptMissingTemplate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.tmpl")
	_, err := BuildPrompt(WritingContext{}, path)
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected missing template error, got %v", err)
	}
}

func TestBuildPromptInvalidTemplate(t *testing.T) {
	path := writeContextFile(t, t.TempDir(), "invalid.tmpl", "{{")
	_, err := BuildPrompt(WritingContext{}, path)
	if err == nil || errors.Unwrap(err) == nil || !strings.HasPrefix(err.Error(), "parse prompt template") {
		t.Fatalf("expected wrapped parse error, got %v", err)
	}
}

func TestBuildPromptExecutionError(t *testing.T) {
	path := writeContextFile(t, t.TempDir(), "broken.tmpl", "partial output {{.Unknown}}")
	prompt, err := BuildPrompt(WritingContext{}, path)
	var execErr template.ExecError
	if !errors.As(err, &execErr) || prompt != "" {
		t.Fatalf("expected execution error and empty prompt, got %v and %q", err, prompt)
	}
}
