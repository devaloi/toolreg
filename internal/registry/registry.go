// Package registry provides the core tool registry with concurrent-safe operations.
package registry

import (
	"fmt"
	"sort"
	"sync"

	"github.com/devaloi/toolreg/internal/tool"
)

// Registry stores tools and provides lookup, registration, and listing.
type Registry struct {
	mu    sync.RWMutex
	tools map[string]*tool.Tool
}

// New creates an empty Registry.
func New() *Registry {
	return &Registry{tools: make(map[string]*tool.Tool)}
}

// Register adds a tool. Returns an error if the name is already taken.
func (r *Registry) Register(t tool.Tool) error {
	if t.Name == "" {
		return fmt.Errorf("tool name must not be empty")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.tools[t.Name]; exists {
		return fmt.Errorf("tool %q already registered", t.Name)
	}
	r.tools[t.Name] = &t
	return nil
}

// Unregister removes a tool by name.
func (r *Registry) Unregister(name string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.tools, name)
}

// Get returns a tool by exact name, or an error if not found.
func (r *Registry) Get(name string) (*tool.Tool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	t, ok := r.tools[name]
	if !ok {
		return nil, fmt.Errorf("tool %q not found", name)
	}
	return t, nil
}

// List returns all registered tools, sorted by name.
func (r *Registry) List() []tool.Tool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]tool.Tool, 0, len(r.tools))
	for _, t := range r.tools {
		result = append(result, *t)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Name < result[j].Name
	})
	return result
}
