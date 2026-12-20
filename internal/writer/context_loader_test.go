package writer

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/giovicente/authorial-writing-agent/internal/article"
)

func writeContextFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadWritingContext(t *testing.T) {
	dir := t.TempDir()
	instructions := writeContextFile(t, dir, "writer.md", "Write a draft")
	style := writeContextFile(t, dir, "STYLE.md", "Use short sentences")
	first := writeContextFile(t, dir, "b.md", "# First\n")
	second := writeContextFile(t, dir, "a.md", "# Second\n")
	request := article.DraftRequest{
		Topic: "Technical debt", Thesis: "Debt has trade-offs",
		Context: []string{"Delivery deadlines"}, Notes: []string{"Maintenance costs"},
		Format: "article", Language: "en-US",
	}
	want := WritingContext{
		Request:      request,
		Instructions: "Write a draft",
		Style:        "Use short sentences",
	}
	for _, tt := range []struct {
		name           string
		paths, samples []string
	}{
		{"single sample", []string{first}, []string{"# First\n"}},
		{"multiple samples", []string{first, second}, []string{"# First\n", "# Second\n"}},
		{"empty slice", []string{}, []string{}},
		{"nil slice", nil, []string{}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := LoadWritingContext(request, instructions, style, tt.paths)
			if err != nil {
				t.Fatal(err)
			}
			expected := want
			expected.Samples = tt.samples
			if !reflect.DeepEqual(got, expected) {
				t.Fatalf("got %#v, want %#v", got, expected)
			}
		})
	}
}

func TestLoadWritingContextMissingFile(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "missing.md")
	instructions := writeContextFile(t, dir, "writer.md", "Write a draft")
	style := writeContextFile(t, dir, "STYLE.md", "Use short sentences")
	first := writeContextFile(t, dir, "first.md", "# First\n")
	for _, tt := range []struct {
		name, instructionsPath, stylePath string
		samples                           []string
		operation                         string
	}{
		{"instructions", missing, style, nil, "read writer instructions"},
		{"style", instructions, missing, nil, "read style profile"},
		{"second sample", instructions, style, []string{first, missing}, "read writing sample"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, err := LoadWritingContext(article.DraftRequest{}, tt.instructionsPath, tt.stylePath, tt.samples)
			var pathErr *os.PathError
			if !errors.Is(err, os.ErrNotExist) || !errors.As(err, &pathErr) || pathErr.Path != missing {
				t.Fatalf("expected missing file %q, got %v", missing, err)
			}
			prefix := fmt.Sprintf("%s %q: ", tt.operation, missing)
			if !strings.HasPrefix(err.Error(), prefix) {
				t.Fatalf("expected error starting with %q, got %v", prefix, err)
			}
		})
	}
}
