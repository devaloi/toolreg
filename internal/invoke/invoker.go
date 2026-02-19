// Package invoke provides tool invocation with schema validation and middleware.
package invoke

import (
	"context"
	"fmt"

	"github.com/devaloi/toolreg/internal/registry"
	"github.com/devaloi/toolreg/internal/schema"
	"github.com/devaloi/toolreg/internal/tool"
)

// Func is the function signature for tool invocation.
type Func func(ctx context.Context, name string, params map[string]any) (*tool.Result, error)

// Middleware wraps a Func to add cross-cutting behavior.
type Middleware func(next Func) Func

// Invoker validates parameters and executes tools.
type Invoker struct {
	reg        *registry.Registry
	middleware []Middleware
}

// New creates an Invoker backed by the given registry.
func New(reg *registry.Registry) *Invoker {
	return &Invoker{reg: reg}
}

// Use appends a middleware to the chain.
func (inv *Invoker) Use(mw Middleware) {
	inv.middleware = append(inv.middleware, mw)
}

// Invoke validates params against the tool's schema and calls the handler.
func (inv *Invoker) Invoke(ctx context.Context, name string, params map[string]any) (*tool.Result, error) {
	chain := inv.buildChain()
	return chain(ctx, name, params)
}

func (inv *Invoker) buildChain() Func {
	var fn Func = inv.baseInvoke
	for i := len(inv.middleware) - 1; i >= 0; i-- {
		fn = inv.middleware[i](fn)
	}
	return fn
}

func (inv *Invoker) baseInvoke(ctx context.Context, name string, params map[string]any) (*tool.Result, error) {
	t, err := inv.reg.Get(name)
	if err != nil {
		return nil, fmt.Errorf("invoke: %w", err)
	}

	if t.Parameters != nil {
		if err := schema.Validate(t.Parameters, params); err != nil {
			return nil, fmt.Errorf("invoke %q: validation failed: %w", name, err)
		}
	}

	if t.Handler == nil {
		return nil, fmt.Errorf("invoke %q: no handler registered", name)
	}

	return t.Handler.Execute(ctx, params)
}
