// Package export converts tool definitions to OpenAI, Anthropic, and MCP formats.
package export

import (
	"github.com/devaloi/toolreg/internal/schema"
	"github.com/devaloi/toolreg/internal/tool"
)

// OpenAIFunction represents a tool in OpenAI function calling format.
type OpenAIFunction struct {
	Type     string            `json:"type"`
	Function OpenAIFunctionDef `json:"function"`
}

// OpenAIFunctionDef is the inner function definition.
type OpenAIFunctionDef struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  *schema.Schema `json:"parameters"`
}

// ToOpenAI converts tools to OpenAI function calling format.
func ToOpenAI(tools []tool.Tool) []OpenAIFunction {
	result := make([]OpenAIFunction, len(tools))
	for i, t := range tools {
		result[i] = OpenAIFunction{
			Type: "function",
			Function: OpenAIFunctionDef{
				Name:        t.Name,
				Description: t.Description,
				Parameters:  t.Parameters,
			},
		}
	}
	return result
}
