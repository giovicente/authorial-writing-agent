package writer

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/giovicente/authorial-writing-agent/internal/article"
)

func TestLoadDraftRequest(t *testing.T) {
	path := filepath.Join(t.TempDir(), "request.json")
	data := `{
		"topic": "Debt", "thesis": "Debt has trade-offs",
		"context": ["Deadline", "Budget"], "notes": ["Costs", "Risks"],
		"format": "article", "language": "pt-BR"
	}`
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	request, err := LoadDraftRequest(path)
	if err != nil {
		t.Fatal(err)
	}
	want := article.DraftRequest{
		Topic: "Debt", Thesis: "Debt has trade-offs",
		Context: []string{"Deadline", "Budget"}, Notes: []string{"Costs", "Risks"},
		Format: "article", Language: "pt-BR",
	}
	if !reflect.DeepEqual(request, want) {
		t.Fatalf("got %+v, want %+v", request, want)
	}
}

func TestExampleDraftRequest(t *testing.T) {
	request, err := LoadDraftRequest("../../examples/draft_request_001.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := request.Validate(); err != nil {
		t.Fatalf("invalid example draft request: %v", err)
	}
}

func TestLoadDraftRequestEmptyJSONObject(t *testing.T) {
	path := filepath.Join(t.TempDir(), "empty.json")
	if err := os.WriteFile(path, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}

	request, err := LoadDraftRequest(path)
	if err != nil {
		t.Fatalf("expected valid JSON, got %v", err)
	}
	if err := request.Validate(); err == nil || err.Error() != "topic is required" {
		t.Fatalf("expected topic is required, got %v", err)
	}
}

func TestLoadDraftRequestMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.json")
	_, err := LoadDraftRequest(path)
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected file not found error, got %v", err)
	}
	if prefix := fmt.Sprintf("read draft request %q: ", path); !strings.HasPrefix(err.Error(), prefix) {
		t.Fatalf("expected error starting with %q, got %v", prefix, err)
	}
}

func TestLoadDraftRequestInvalidJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "invalid.json")
	if err := os.WriteFile(path, []byte(`{"topic":`), 0600); err != nil {
		t.Fatal(err)
	}

	_, err := LoadDraftRequest(path)
	var syntaxErr *json.SyntaxError
	if !errors.As(err, &syntaxErr) {
		t.Fatalf("expected JSON syntax error, got %v", err)
	}
	if prefix := fmt.Sprintf("decode draft request %q: ", path); !strings.HasPrefix(err.Error(), prefix) {
		t.Fatalf("expected error starting with %q, got %v", prefix, err)
	}
}
