package invoke

import (
	"context"
	"errors"
	"testing"

	"github.com/devaloi/toolreg/internal/registry"
	"github.com/devaloi/toolreg/internal/schema"
	"github.com/devaloi/toolreg/internal/tool"
)

func setupInvoker() *Invoker {
	reg := registry.New()
	s := schema.Object().
		Property("a", schema.Number().Build()).
		Property("b", schema.Number().Build()).
		Required("a", "b").
		Build()

	_ = reg.Register(tool.Tool{
		Name:        "adder",
		Description: "Adds two numbers",
		Category:    "math",
		Parameters:  s,
		Handler: tool.HandlerFunc(func(_ context.Context, params map[string]any) (*tool.Result, error) {
			a, _ := params["a"].(float64)
			b, _ := params["b"].(float64)
			return tool.NewResult(a + b), nil
		}),
	})

	_ = reg.Register(tool.Tool{
		Name:        "no-handler",
		Description: "Tool with no handler",
		Parameters:  schema.Object().Build(),
	})

	return New(reg)
}

func TestInvoke_Valid(t *testing.T) {
	inv := setupInvoker()
	result, err := inv.Invoke(context.Background(), "adder", map[string]any{"a": 2.0, "b": 3.0})
	if err != nil {
		t.Fatalf("Invoke() error: %v", err)
	}
	if result.Output != 5.0 {
		t.Errorf("expected 5, got %v", result.Output)
	}
}

func TestInvoke_ValidationFailure(t *testing.T) {
	inv := setupInvoker()
	_, err := inv.Invoke(context.Background(), "adder", map[string]any{"a": "not_a_number"})
	if err == nil {
		t.Fatal("expected validation error")
	}
}

func TestInvoke_UnknownTool(t *testing.T) {
	inv := setupInvoker()
	_, err := inv.Invoke(context.Background(), "unknown", nil)
	if err == nil {
		t.Fatal("expected error for unknown tool")
	}
}

func TestInvoke_NoHandler(t *testing.T) {
	inv := setupInvoker()
	_, err := inv.Invoke(context.Background(), "no-handler", map[string]any{})
	if err == nil {
		t.Fatal("expected error for nil handler")
	}
}

func TestInvoke_HandlerError(t *testing.T) {
	reg := registry.New()
	_ = reg.Register(tool.Tool{
		Name:        "failing",
		Description: "Always fails",
		Parameters:  schema.Object().Build(),
		Handler: tool.HandlerFunc(func(_ context.Context, _ map[string]any) (*tool.Result, error) {
			return nil, errors.New("handler error")
		}),
	})

	inv := New(reg)
	_, err := inv.Invoke(context.Background(), "failing", map[string]any{})
	if err == nil {
		t.Fatal("expected handler error")
	}
}
