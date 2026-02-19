package registry

import (
	"testing"
)

func setupSearchRegistry() *Registry {
	r := New()
	_ = r.Register(newTestTool("calculator", "math", []string{"math", "compute", "arithmetic"}))
	_ = r.Register(newTestTool("weather", "data", []string{"weather", "api"}))
	_ = r.Register(newTestTool("search", "data", []string{"web", "search"}))
	_ = r.Register(newTestTool("math-advanced", "math", []string{"math", "algebra"}))
	return r
}

func TestSearchByName_Exact(t *testing.T) {
	r := setupSearchRegistry()
	results := r.Search(Query{Name: "calculator"})
	if len(results) == 0 {
		t.Fatal("expected at least 1 result")
	}
	if results[0].Name != "calculator" {
		t.Errorf("expected calculator first, got %s", results[0].Name)
	}
}

func TestSearchByName_Substring(t *testing.T) {
	r := setupSearchRegistry()
	results := r.Search(Query{Name: "calc"})
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
}

func TestSearchByTags(t *testing.T) {
	r := setupSearchRegistry()
	results := r.Search(Query{Tags: []string{"math"}})
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
}

func TestSearchByCategory(t *testing.T) {
	r := setupSearchRegistry()
	results := r.Search(Query{Category: "data"})
	if len(results) != 2 {
		t.Fatalf("expected 2 results for category data, got %d", len(results))
	}
}

func TestSearchCombined(t *testing.T) {
	r := setupSearchRegistry()
	results := r.Search(Query{Tags: []string{"math"}, Category: "math"})
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
}

func TestSearchNoResults(t *testing.T) {
	r := setupSearchRegistry()
	results := r.Search(Query{Name: "nonexistent"})
	if len(results) != 0 {
		t.Fatalf("expected 0 results, got %d", len(results))
	}
}

func TestSearchEmpty(t *testing.T) {
	r := setupSearchRegistry()
	results := r.Search(Query{})
	if len(results) != 4 {
		t.Fatalf("expected all 4 tools with empty query, got %d", len(results))
	}
}
