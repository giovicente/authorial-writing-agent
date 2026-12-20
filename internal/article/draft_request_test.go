package article

import "testing"

func TestDraftRequestValidate(t *testing.T) {
	for _, format := range []string{"article", "linkedin_post"} {
		for _, language := range []string{"pt-BR", "en-US", "es-ES"} {
			r := DraftRequest{Topic: "Debt", Thesis: "Debt has trade-offs", Format: format, Language: language}
			if err := r.Validate(); err != nil {
				t.Errorf("%s/%s without context or notes: %v", format, language, err)
			}
		}
	}
}

func TestDraftRequestValidateInvalidFields(t *testing.T) {
	tests := []struct {
		name   string
		change func(*DraftRequest)
		want   string
	}{
		{"empty topic", func(r *DraftRequest) { r.Topic = "" }, "topic is required"},
		{"blank topic", func(r *DraftRequest) { r.Topic = "  " }, "topic is required"},
		{"empty thesis", func(r *DraftRequest) { r.Thesis = "" }, "thesis is required"},
		{"blank thesis", func(r *DraftRequest) { r.Thesis = "\t" }, "thesis is required"},
		{"empty format", func(r *DraftRequest) { r.Format = "" }, `format must be article or linkedin_post (provided: "")`},
		{"unknown format", func(r *DraftRequest) { r.Format = "post" }, `format must be article or linkedin_post (provided: "post")`},
		{"empty language", func(r *DraftRequest) { r.Language = "" }, `language must be pt-BR, en-US or es-ES (provided: "")`},
		{"unknown language", func(r *DraftRequest) { r.Language = "pt-PT" }, `language must be pt-BR, en-US or es-ES (provided: "pt-PT")`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := DraftRequest{Topic: "Debt", Thesis: "Debt has trade-offs", Format: "article", Language: "pt-BR"}
			tt.change(&r)
			if err := r.Validate(); err == nil || err.Error() != tt.want {
				t.Fatalf("expected %q, got %v", tt.want, err)
			}
		})
	}
}
