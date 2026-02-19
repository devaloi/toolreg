// Package tool defines the tool type and handler interface for toolreg.
package tool

import (
	"github.com/devaloi/toolreg/internal/schema"
)

// Tool represents a registered tool with its schema and handler.
type Tool struct {
	Name        string         `json:"name" yaml:"name"`
	Description string         `json:"description" yaml:"description"`
	Category    string         `json:"category" yaml:"category"`
	Tags        []string       `json:"tags" yaml:"tags"`
	Parameters  *schema.Schema `json:"parameters" yaml:"parameters"`
	Handler     Handler        `json:"-" yaml:"-"`
}
