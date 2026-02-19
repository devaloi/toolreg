package tool

import "context"

// Handler executes a tool with the given parameters.
type Handler interface {
	Execute(ctx context.Context, params map[string]any) (*Result, error)
}

// HandlerFunc adapts a function to the Handler interface.
type HandlerFunc func(ctx context.Context, params map[string]any) (*Result, error)

// Execute calls the underlying function.
func (f HandlerFunc) Execute(ctx context.Context, params map[string]any) (*Result, error) {
	return f(ctx, params)
}
