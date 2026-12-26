package llm

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/option"
)

func TestOpenAIClientGenerate(t *testing.T) {
	const prompt = "Write an article about technical debt."
	const output = `"output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":"# Draft\n"}]}]`
	for _, tt := range []struct {
		name    string
		code    int
		body    string
		want    string
		wantErr string
	}{
		{"success", 200, `{"status":"completed",` + output + `}`, "# Draft\n", ""},
		{"partial draft", 200, `{"status":"incomplete","incomplete_details":{"reason":"max_output_tokens"},` + output + `}`, "", "OpenAI response incomplete: max_output_tokens"},
		{"failed", 200, `{"status":"failed","error":{"message":"generation failed"}}`, "", "OpenAI response failed: generation failed"},
		{"pending", 200, `{"status":"in_progress"}`, "", "unexpected OpenAI response status \"in_progress\""},
		{"empty", 200, `{"status":"completed","output":[]}`, "", "no draft text"},
		{"blank", 200, `{"status":"completed","output":[{"type":"message","content":[{"type":"output_text","text":" \n"}]}]}`, "", "no draft text"},
		{"API error", 400, `{"error":{"message":"invalid request","type":"invalid_request_error"}}`, "", "create OpenAI response"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != "/v1/responses" {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
				}
				if r.Header.Get("Authorization") != "Bearer test-key" {
					t.Error("expected API key from environment")
				}
				var body struct {
					Model, Input string
					Store        *bool
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Model != "test-model" || body.Input != prompt {
					t.Errorf("unexpected body: %+v, error: %v", body, err)
				}
				if body.Store == nil || *body.Store {
					t.Error("expected explicit store: false")
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.code)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer server.Close()
			t.Setenv("OPENAI_BASE_URL", server.URL+"/v1/")
			t.Setenv("OPENAI_API_KEY", "test-key")
			client := NewOpenAIClient("test-model")
			client.client.Responses.Options = append(client.client.Responses.Options, option.WithHTTPClient(server.Client()))
			got, err := client.Generate(context.Background(), prompt)
			if got != tt.want || (err != nil) != (tt.wantErr != "") {
				t.Fatalf("Generate() = (%q, %v), want draft %q and error containing %q", got, err, tt.want, tt.wantErr)
			}
			if err != nil && !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("error = %q, want substring %q", err, tt.wantErr)
			}
			var apiErr *openai.Error
			if tt.code == 400 && (!errors.As(err, &apiErr) || apiErr.StatusCode != tt.code) {
				t.Fatalf("expected wrapped API error, got %v", err)
			}
		})
	}
}

func TestOpenAIClientCancelledContext(t *testing.T) {
	t.Setenv("OPENAI_BASE_URL", "https://127.0.0.1:1/v1/")
	t.Setenv("OPENAI_API_KEY", "test-key")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	draft, err := NewOpenAIClient("test-model").Generate(ctx, "Write a draft.")
	if draft != "" || !errors.Is(err, context.Canceled) {
		t.Fatalf("Generate() = (%q, %v), want empty draft and context.Canceled", draft, err)
	}
}
