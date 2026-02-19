package export

import (
	"github.com/devaloi/toolreg/internal/schema"
	"github.com/devaloi/toolreg/internal/tool"
)

// AnthropicTool represents a tool in Anthropic tool_use format.
type AnthropicTool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema *schema.Schema `json:"input_schema"`
}

// ToAnthropic converts tools to Anthropic tool_use format.
func ToAnthropic(tools []tool.Tool) []AnthropicTool {
	result := make([]AnthropicTool, len(tools))
	for i, t := range tools {
		result[i] = AnthropicTool{
			Name:        t.Name,
			Description: t.Description,
			InputSchema: t.Parameters,
		}
	}
	return result
}
