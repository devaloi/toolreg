package export

import (
	"encoding/json"
	"testing"

	"github.com/devaloi/toolreg/internal/schema"
	"github.com/devaloi/toolreg/internal/tool"
)

func testTools() []tool.Tool {
	s := schema.Object().
		Property("operation", schema.String().Enum("add", "subtract").Build()).
		Property("a", schema.Number().Build()).
		Property("b", schema.Number().Build()).
		Required("operation", "a", "b").
		Build()

	return []tool.Tool{{
		Name:        "calculator",
		Description: "Perform arithmetic",
		Category:    "math",
		Tags:        []string{"math"},
		Parameters:  s,
	}}
}

func TestToOpenAI(t *testing.T) {
	result := ToOpenAI(testTools())
	if len(result) != 1 {
		t.Fatalf("expected 1, got %d", len(result))
	}
	if result[0].Type != "function" {
		t.Errorf("expected type function, got %s", result[0].Type)
	}
	if result[0].Function.Name != "calculator" {
		t.Errorf("expected name calculator, got %s", result[0].Function.Name)
	}

	data, err := json.Marshal(result[0])
	if err != nil {
		t.Fatalf("json marshal error: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("json unmarshal error: %v", err)
	}
	fn, ok := m["function"].(map[string]any)
	if !ok {
		t.Fatal("expected function object")
	}
	if fn["name"] != "calculator" {
		t.Errorf("JSON name mismatch: %v", fn["name"])
	}
}

func TestToAnthropic(t *testing.T) {
	result := ToAnthropic(testTools())
	if len(result) != 1 {
		t.Fatalf("expected 1, got %d", len(result))
	}
	if result[0].Name != "calculator" {
		t.Errorf("expected calculator, got %s", result[0].Name)
	}
	if result[0].InputSchema == nil {
		t.Error("expected non-nil input_schema")
	}

	data, err := json.Marshal(result[0])
	if err != nil {
		t.Fatalf("json marshal error: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("json unmarshal error: %v", err)
	}
	if _, ok := m["input_schema"]; !ok {
		t.Error("expected input_schema key in JSON")
	}
}

func TestToMCP(t *testing.T) {
	result := ToMCP(testTools())
	if len(result) != 1 {
		t.Fatalf("expected 1, got %d", len(result))
	}
	if result[0].Name != "calculator" {
		t.Errorf("expected calculator, got %s", result[0].Name)
	}

	data, err := json.Marshal(result[0])
	if err != nil {
		t.Fatalf("json marshal error: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("json unmarshal error: %v", err)
	}
	if _, ok := m["inputSchema"]; !ok {
		t.Error("expected inputSchema key in JSON")
	}
}

func TestExportEmptyTools(t *testing.T) {
	openai := ToOpenAI(nil)
	if len(openai) != 0 {
		t.Errorf("expected empty openai export, got %d", len(openai))
	}
	anthropic := ToAnthropic(nil)
	if len(anthropic) != 0 {
		t.Errorf("expected empty anthropic export, got %d", len(anthropic))
	}
	mcp := ToMCP(nil)
	if len(mcp) != 0 {
		t.Errorf("expected empty mcp export, got %d", len(mcp))
	}
}
