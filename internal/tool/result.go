package tool

// Result holds the output of a tool invocation.
type Result struct {
	Output   any            `json:"output"`
	Metadata map[string]any `json:"metadata,omitempty"`
}

// NewResult creates a Result with the given output.
func NewResult(output any) *Result {
	return &Result{Output: output}
}

// WithMetadata adds a metadata key-value pair.
func (r *Result) WithMetadata(key string, value any) *Result {
	if r.Metadata == nil {
		r.Metadata = make(map[string]any)
	}
	r.Metadata[key] = value
	return r
}
