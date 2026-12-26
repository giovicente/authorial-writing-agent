package writer

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/giovicente/authorial-writing-agent/internal/article"
	"github.com/giovicente/authorial-writing-agent/internal/llm"
)

func writeContextFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

type recordingClient struct {
	calls  int
	ctx    context.Context
	prompt string
}

func (c *recordingClient) Generate(ctx context.Context, prompt string) (string, error) {
	c.calls++
	c.ctx, c.prompt = ctx, prompt
	return "# Draft\n", nil
}

func TestGenerateDraftUseCaseExecute(t *testing.T) {
	dir := t.TempDir()
	request := article.DraftRequest{
		Topic: "Debt", Thesis: "Plan repayment", Format: "article", Language: "en-US",
	}
	client := &recordingClient{}
	uc := GenerateDraftUseCase{
		Client:           client,
		InstructionsPath: writeContextFile(t, dir, "instructions", "Write"),
		StylePath:        writeContextFile(t, dir, "style", "Brief"),
		SamplePaths:      []string{writeContextFile(t, dir, "sample", "Example")},
		TemplatePath:     writeContextFile(t, dir, "prompt", "{{.Instructions}}|{{.Request.Topic}}|{{.Style}}|{{index .Samples 0}}"),
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	draft, err := uc.Execute(ctx, request)
	if err != nil || draft != "# Draft\n" {
		t.Fatalf("Execute() = (%q, %v)", draft, err)
	}
	if client.calls != 1 {
		t.Fatalf("Generate called %d times, want 1", client.calls)
	}
	if client.ctx != ctx || client.prompt != "Write|Debt|Brief|Example" {
		t.Fatalf("unexpected Generate arguments: %v, %q", client.ctx, client.prompt)
	}

	missingInstructions, missingTemplate := uc, uc
	missingInstructions.InstructionsPath = dir + "/missing"
	missingTemplate.TemplatePath = dir + "/missing"
	for _, tt := range []struct {
		stage   string
		uc      GenerateDraftUseCase
		request article.DraftRequest
		cause   error
	}{
		{"validate draft request", uc, article.DraftRequest{}, nil},
		{"load writing context", missingInstructions, request, os.ErrNotExist},
		{"build prompt", missingTemplate, request, os.ErrNotExist},
	} {
		t.Run(tt.stage, func(t *testing.T) {
			client := &recordingClient{}
			tt.uc.Client = client
			draft, err := tt.uc.Execute(ctx, tt.request)
			if client.calls != 0 {
				t.Fatalf("Generate called %d times, want 0", client.calls)
			}
			if draft != "" || err == nil || !strings.Contains(err.Error(), tt.stage) {
				t.Fatalf("Execute() = (%q, %v)", draft, err)
			}
			if tt.cause != nil && !errors.Is(err, tt.cause) {
				t.Fatalf("expected %v, got %v", tt.cause, err)
			}
		})
	}

	t.Run("generate draft", func(t *testing.T) {
		failure := errors.New("generation failed")
		uc := uc
		uc.Client = llm.FakeClient{Err: failure}
		draft, err := uc.Execute(ctx, request)
		if draft != "" || !errors.Is(err, failure) || !strings.Contains(err.Error(), "generate draft") {
			t.Fatalf("Execute() = (%q, %v), want empty draft and wrapped generation error", draft, err)
		}
	})

	t.Run("cancelled context", func(t *testing.T) {
		canceled, cancel := context.WithCancel(ctx)
		cancel()
		uc := uc
		uc.Client = llm.FakeClient{Response: "# Draft"}
		draft, err := uc.Execute(canceled, request)
		if draft != "" || !errors.Is(err, context.Canceled) {
			t.Fatalf("Execute() = (%q, %v), want empty draft and context.Canceled", draft, err)
		}
	})
}
