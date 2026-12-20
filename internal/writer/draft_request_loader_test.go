package writer

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadDraftRequest(t *testing.T) {
	request, err := LoadDraftRequest("../../examples/draft_request_001.json")
	if err != nil {
		t.Fatal(err)
	}
	if request.Topic != "The importance of technical debt management" ||
		request.Language != "pt-BR" || len(request.Context) != 1 || len(request.Notes) != 3 {
		t.Fatalf("unexpected draft request: %+v", request)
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
