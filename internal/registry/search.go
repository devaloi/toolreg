package registry

import (
	"sort"
	"strings"

	"github.com/devaloi/toolreg/internal/tool"
)

// Query specifies search criteria for tool discovery.
type Query struct {
	Name     string   // Fuzzy substring match on tool name
	Tags     []string // Match tools with any of these tags
	Category string   // Exact match on category
}

type scored struct {
	tool  tool.Tool
	score int
}

// Search returns tools matching the query, sorted by relevance.
func (r *Registry) Search(q Query) []tool.Tool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var matches []scored
	for _, t := range r.tools {
		s := matchScore(*t, q)
		if s > 0 {
			matches = append(matches, scored{tool: *t, score: s})
		}
	}

	sort.Slice(matches, func(i, j int) bool {
		if matches[i].score != matches[j].score {
			return matches[i].score > matches[j].score
		}
		return matches[i].tool.Name < matches[j].tool.Name
	})

	result := make([]tool.Tool, len(matches))
	for i, m := range matches {
		result[i] = m.tool
	}
	return result
}

func matchScore(t tool.Tool, q Query) int {
	score := 0
	matched := false

	if q.Name != "" {
		lower := strings.ToLower(t.Name)
		query := strings.ToLower(q.Name)
		if lower == query {
			score += 10
			matched = true
		} else if strings.Contains(lower, query) {
			score += 5
			matched = true
		}
	}

	if len(q.Tags) > 0 {
		tagSet := make(map[string]bool, len(t.Tags))
		for _, tag := range t.Tags {
			tagSet[strings.ToLower(tag)] = true
		}
		for _, qt := range q.Tags {
			if tagSet[strings.ToLower(qt)] {
				score += 3
				matched = true
			}
		}
	}

	if q.Category != "" {
		if strings.EqualFold(t.Category, q.Category) {
			score += 4
			matched = true
		}
	}

	// If no criteria specified, match everything
	if q.Name == "" && len(q.Tags) == 0 && q.Category == "" {
		return 1
	}

	if !matched {
		return 0
	}
	return score
}
