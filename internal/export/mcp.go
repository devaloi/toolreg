package export

import (
	"github.com/devaloi/toolreg/internal/schema"
	"github.com/devaloi/toolreg/internal/tool"
)

// MCPTool represents a tool in MCP (Model Context Protocol) format.
type MCPTool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema *schema.Schema `json:"inputSchema"`
}

// ToMCP converts tools to MCP tool format.
func ToMCP(tools []tool.Tool) []MCPTool {
	result := make([]MCPTool, len(tools))
	for i, t := range tools {
		result[i] = MCPTool{
			Name:        t.Name,
			Description: t.Description,
			InputSchema: t.Parameters,
		}
	}
	return result
}
