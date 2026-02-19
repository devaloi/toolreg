package tool

import (
	"context"
	"testing"

	"github.com/devaloi/toolreg/internal/schema"
)

func TestToolCreation(t *testing.T) {
	s := schema.Object().
		Property("x", schema.Number().Build()).
		Required("x").
		Build()

	tl := Tool{
		Name:        "test-tool",
		Description: "A test tool",
		Category:    "testing",
		Tags:        []string{"test"},
		Parameters:  s,
	}

	if tl.Name != "test-tool" {
		t.Errorf("expected name test-tool, got %s", tl.Name)
	}
	if tl.Category != "testing" {
		t.Errorf("expected category testing, got %s", tl.Category)
	}
}

func TestHandlerFunc(t *testing.T) {
	h := HandlerFunc(func(_ context.Context, params map[string]any) (*Result, error) {
		return NewResult(params["x"]), nil
	})

	result, err := h.Execute(context.Background(), map[string]any{"x": 42})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Output != 42 {
		t.Errorf("expected output 42, got %v", result.Output)
	}
}

func TestResultMetadata(t *testing.T) {
	r := NewResult("hello").WithMetadata("duration", "5ms")
	if r.Metadata["duration"] != "5ms" {
		t.Errorf("expected metadata duration=5ms, got %v", r.Metadata["duration"])
	}
}
