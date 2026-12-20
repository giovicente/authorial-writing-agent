package article

type DraftRequest struct {
	Topic    string   `json:"topic"`
	Thesis   string   `json:"thesis"`
	Context  []string `json:"context"`
	Notes    []string `json:"notes"`
	Format   string   `json:"format"`
	Language string   `json:"language"`
}
