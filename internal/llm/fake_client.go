package llm

import "context"

var _ Client = FakeClient{}

type FakeClient struct {
	Response string
	Err      error
}

func (f FakeClient) Generate(
	ctx context.Context,
	_ string,
) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if f.Err != nil {
		return "", f.Err
	}
	return f.Response, nil
}
