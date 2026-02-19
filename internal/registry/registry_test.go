package registry

import (
	"sync"
	"testing"

	"github.com/devaloi/toolreg/internal/schema"
	"github.com/devaloi/toolreg/internal/tool"
)

func newTestTool(name, category string, tags []string) tool.Tool {
	return tool.Tool{
		Name:        name,
		Description: "Test tool " + name,
		Category:    category,
		Tags:        tags,
		Parameters:  schema.Object().Build(),
	}
}

func TestRegisterAndGet(t *testing.T) {
	r := New()
	tl := newTestTool("calc", "math", []string{"math"})

	if err := r.Register(tl); err != nil {
		t.Fatalf("Register() error: %v", err)
	}

	got, err := r.Get("calc")
	if err != nil {
		t.Fatalf("Get() error: %v", err)
	}
	if got.Name != "calc" {
		t.Errorf("expected name calc, got %s", got.Name)
	}
}

func TestRegisterDuplicate(t *testing.T) {
	r := New()
	tl := newTestTool("calc", "math", nil)
	_ = r.Register(tl)

	err := r.Register(tl)
	if err == nil {
		t.Fatal("expected error for duplicate registration")
	}
}

func TestRegisterEmptyName(t *testing.T) {
	r := New()
	err := r.Register(tool.Tool{})
	if err == nil {
		t.Fatal("expected error for empty name")
	}
}

func TestUnregister(t *testing.T) {
	r := New()
	_ = r.Register(newTestTool("calc", "math", nil))
	r.Unregister("calc")

	_, err := r.Get("calc")
	if err == nil {
		t.Fatal("expected error after unregister")
	}
}

func TestGetNotFound(t *testing.T) {
	r := New()
	_, err := r.Get("nonexistent")
	if err == nil {
		t.Fatal("expected error for missing tool")
	}
}

func TestList(t *testing.T) {
	r := New()
	_ = r.Register(newTestTool("beta", "misc", nil))
	_ = r.Register(newTestTool("alpha", "misc", nil))

	tools := r.List()
	if len(tools) != 2 {
		t.Fatalf("expected 2 tools, got %d", len(tools))
	}
	if tools[0].Name != "alpha" || tools[1].Name != "beta" {
		t.Error("expected tools sorted by name")
	}
}

func TestConcurrentAccess(t *testing.T) {
	r := New()
	var wg sync.WaitGroup

	for i := range 50 {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			name := "tool-" + string(rune('A'+n%26))
			_ = r.Register(newTestTool(name, "test", nil))
			r.List()
			_, _ = r.Get(name)
		}(i)
	}
	wg.Wait()

	if len(r.List()) == 0 {
		t.Fatal("expected at least one tool after concurrent registration")
	}
}
