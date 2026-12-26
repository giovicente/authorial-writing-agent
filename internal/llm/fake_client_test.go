package llm

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestFakeClientGenerate(t *testing.T) {
	const draft = "# Architecture\n\nI started with a question."
	failure := errors.New("generation failed")
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	expired, stop := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer stop()

	for _, tt := range []struct {
		name    string
		ctx     context.Context
		err     error
		want    string
		wantErr error
	}{
		{"successful generation", context.Background(), nil, draft, nil},
		{"generation failure", context.Background(), failure, "", failure},
		{"cancelled context", canceled, nil, "", context.Canceled},
		{"expired deadline", expired, nil, "", context.DeadlineExceeded},
		{"error precedence/cancelled", canceled, failure, "", context.Canceled},
		{"error precedence/expired", expired, failure, "", context.DeadlineExceeded},
	} {
		t.Run(tt.name, func(t *testing.T) {
			client := FakeClient{Response: draft, Err: tt.err}
			got, err := client.Generate(tt.ctx, "Write an article about architecture.")
			if got != tt.want || err != tt.wantErr {
				t.Fatalf("Generate() = (%q, %v), want (%q, %v)", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
