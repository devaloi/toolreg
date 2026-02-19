# A08: toolreg — JSON Schema Tool Registry for AI Agents

**Catalog ID:** A08 | **Size:** S | **Language:** Go
**Repo name:** `toolreg`
**One-liner:** A JSON Schema-based tool registry for AI agent tool management — register, validate, discover, and invoke tools with schema validation and multi-format export.

---

## Why This Stands Out

- **AI-native tooling** — built for the function-calling era: tools defined with JSON Schema, matching OpenAI and MCP formats
- **Schema validation** — parameters validated against JSON Schema before invocation, catching errors before they hit the LLM
- **Multi-format export** — export tools to OpenAI function calling format, Anthropic tool format, and MCP tool format from a single registry
- **Discovery system** — search by tags, filter by category, fuzzy name matching — agents can discover tools at runtime
- **Middleware chain** — logging, timeout, retry, circuit breaker — production patterns for tool execution
- **CLI for testing** — list registered tools, invoke with JSON input, validate schemas from the terminal
- **YAML/JSON definitions** — define tools in static files, load on startup, no code required for simple tools
- **Zero external deps** beyond JSON Schema — stdlib HTTP, stdlib JSON, clean Go interfaces

---

## Architecture

```
toolreg/
├── cmd/
│   └── toolreg/
│       └── main.go              # CLI: list, invoke, validate, export
├── internal/
│   ├── registry/
│   │   ├── registry.go          # Core registry: Register, Unregister, Get, List
│   │   ├── registry_test.go
│   │   ├── search.go            # Discovery: search by tags, category, name
│   │   └── search_test.go
│   ├── schema/
│   │   ├── validator.go         # JSON Schema validation engine
│   │   ├── validator_test.go
│   │   ├── types.go             # Schema types: string, number, boolean, array, object
│   │   └── builder.go           # Fluent schema builder API
│   ├── tool/
│   │   ├── tool.go              # Tool definition type
│   │   ├── handler.go           # Handler interface and typed handler
│   │   └── result.go            # ToolResult: output, error, metadata
│   ├── invoke/
│   │   ├── invoker.go           # Tool invocation with validation
│   │   ├── invoker_test.go
│   │   └── middleware.go        # Middleware: logging, timeout, retry, circuit breaker
│   ├── loader/
│   │   ├── loader.go            # Load tool definitions from YAML/JSON files
│   │   ├── loader_test.go
│   │   └── builtin.go           # Built-in example tools
│   └── export/
│       ├── openai.go            # Export to OpenAI function calling format
│       ├── anthropic.go         # Export to Anthropic tool_use format
│       ├── mcp.go               # Export to MCP tool format
│       └── export_test.go
├── tools/
│   ├── calculator.yaml          # Example tool: calculator
│   ├── weather.yaml             # Example tool: weather lookup
│   └── search.yaml              # Example tool: web search
├── testdata/
│   ├── valid_tool.yaml
│   ├── invalid_tool.yaml
│   └── schemas/
├── go.mod
├── go.sum
├── Makefile
├── .gitignore
├── .golangci.yml
├── LICENSE
└── README.md
```

---

## Tool Definition Format

```yaml
# tools/calculator.yaml
name: calculator
description: Perform basic arithmetic operations
category: math
tags: [math, compute, arithmetic]
parameters:
  type: object
  properties:
    operation:
      type: string
      enum: [add, subtract, multiply, divide]
      description: The arithmetic operation to perform
    a:
      type: number
      description: First operand
    b:
      type: number
      description: Second operand
  required: [operation, a, b]
```

---

## Export Formats

### OpenAI Function Calling

```json
{
  "type": "function",
  "function": {
    "name": "calculator",
    "description": "Perform basic arithmetic operations",
    "parameters": {
      "type": "object",
      "properties": {
        "operation": { "type": "string", "enum": ["add", "subtract", "multiply", "divide"] },
        "a": { "type": "number" },
        "b": { "type": "number" }
      },
      "required": ["operation", "a", "b"]
    }
  }
}
```

### MCP Tool Format

```json
{
  "name": "calculator",
  "description": "Perform basic arithmetic operations",
  "inputSchema": {
    "type": "object",
    "properties": { ... },
    "required": ["operation", "a", "b"]
  }
}
```

---

## API Surface

```go
// Create registry
reg := toolreg.NewRegistry()

// Register with handler
reg.Register(toolreg.Tool{
    Name:        "calculator",
    Description: "Perform basic arithmetic operations",
    Category:    "math",
    Tags:        []string{"math", "compute"},
    Parameters:  schema,
    Handler:     calculatorHandler,
})

// Load from files
reg.LoadDir("./tools/")

// Discover
tools := reg.Search(toolreg.Query{
    Tags:     []string{"math"},
    Category: "math",
})

// Invoke with validation
result, err := reg.Invoke("calculator", map[string]any{
    "operation": "add",
    "a":         2,
    "b":         3,
})
// result.Output = 5

// Export
openaiTools := export.ToOpenAI(reg.List())
mcpTools := export.ToMCP(reg.List())
anthropicTools := export.ToAnthropic(reg.List())

// Middleware
reg.Use(invoke.LoggingMiddleware(logger))
reg.Use(invoke.TimeoutMiddleware(5 * time.Second))
reg.Use(invoke.RetryMiddleware(3))
reg.Use(invoke.CircuitBreakerMiddleware(5, 30*time.Second))
```

---

## CLI Usage

```
toolreg list                           # List all registered tools
toolreg list --category=math           # Filter by category
toolreg list --tags=math,compute       # Filter by tags
toolreg describe calculator            # Show tool schema details
toolreg invoke calculator '{"operation":"add","a":2,"b":3}'
toolreg validate calculator '{"operation":"add","a":"not_a_number"}'
toolreg export --format=openai         # Export all tools in OpenAI format
toolreg export --format=mcp            # Export all tools in MCP format
toolreg load ./tools/                  # Load and validate tool definitions
```

---

## Tech Stack

| Component | Choice |
|-----------|--------|
| Language | Go 1.26 |
| JSON Schema | Custom validator (subset: types, required, enum, min/max, pattern) |
| YAML | `gopkg.in/yaml.v3` |
| CLI | stdlib `flag` with subcommands |
| Testing | stdlib `testing` |
| Linting | golangci-lint |

---

## Phased Build Plan

### Phase 1: Schema & Tool Types

**1.1 — Project setup**
- `go mod init github.com/devaloi/toolreg`
- Create directory structure, Makefile, .gitignore, .golangci.yml
- Add LICENSE (MIT)

**1.2 — JSON Schema types**
- Schema type: object with properties, each property has type, description, enum, required
- Supported types: string, number, integer, boolean, array, object
- Constraints: enum, minimum, maximum, minLength, maxLength, pattern
- Fluent builder: `schema.Object().Property("name", schema.String().Required()).Build()`

**1.3 — Schema validator**
- `Validate(schema, data map[string]any) error`
- Check required fields present
- Check types match (string is string, number is number)
- Check enum values, min/max, pattern regex
- Collect all errors (don't stop at first)
- Table-driven tests: valid, missing required, wrong type, enum mismatch, constraint violations

**1.4 — Tool definition type**
- Tool struct: Name, Description, Category, Tags, Parameters (schema), Handler
- Handler interface: `Execute(params map[string]any) (*Result, error)`
- Result struct: Output (any), Metadata (map)
- Tests: tool creation, handler execution

### Phase 2: Registry & Discovery

**2.1 — Core registry**
- `Register(tool Tool) error` — validate name uniqueness, validate schema
- `Unregister(name string)` — remove tool
- `Get(name string) (*Tool, error)` — get by exact name
- `List() []Tool` — list all tools
- Concurrent-safe (RWMutex)
- Tests: register, unregister, get, list, duplicate name error

**2.2 — Discovery search**
- `Search(query Query) []Tool`
- Query: Name (fuzzy substring match), Tags (any match), Category (exact)
- Sort results by relevance (exact name > name contains > tag match)
- Tests: search by name, by tags, by category, combined filters, no results

**2.3 — File loader**
- Load YAML/JSON tool definition files from directory
- Parse into Tool structs with schema
- Validate on load (schema is valid, required fields present)
- `LoadDir(path string) error` — load all `.yaml` and `.json` files
- `LoadFile(path string) error` — load single file
- Tests: load valid file, invalid file, missing fields, directory with multiple files

### Phase 3: Invocation & Middleware

**3.1 — Invoker**
- `Invoke(name string, params map[string]any) (*Result, error)`
- Validate params against tool's JSON Schema before calling handler
- Call handler with validated params
- Return result or error
- Tests: valid invocation, validation failure, handler error, unknown tool

**3.2 — Middleware chain**
- `Middleware func(next InvokeFunc) InvokeFunc`
- `Use(middleware)` — add to chain
- Built-in middleware:
  - **Logging** — log tool name, params (redacted), duration, result/error
  - **Timeout** — cancel invocation after configurable duration
  - **Retry** — retry on error with configurable attempts and backoff
  - **Circuit breaker** — open circuit after N consecutive failures, half-open after cooldown
- Tests: middleware ordering, timeout cancels, retry retries, circuit breaker opens/closes

### Phase 4: Export, CLI & Polish

**4.1 — Export formats**
- `ToOpenAI(tools []Tool) []OpenAIFunction` — convert to OpenAI function calling format
- `ToAnthropic(tools []Tool) []AnthropicTool` — convert to Anthropic tool_use format
- `ToMCP(tools []Tool) []MCPTool` — convert to MCP tool list format
- Tests: export produces valid JSON, correct field mapping, round-trip comparison

**4.2 — CLI**
- Subcommands: `list`, `describe`, `invoke`, `validate`, `export`, `load`
- Load tools from `./tools/` directory by default
- `--format` flag for export (openai, anthropic, mcp, json)
- JSON output for all commands (machine-parseable)
- Tests: CLI runs without error, output matches expected

**4.3 — Built-in example tools**
- Calculator: add, subtract, multiply, divide
- Echo: return input as output (useful for testing)
- Example tool YAML files in `tools/` directory

**4.4 — README**
- Badges, install, quick start
- Tool definition format reference
- API reference: Register, Invoke, Search, Export
- CLI usage reference
- Export format examples (OpenAI, Anthropic, MCP)
- Middleware documentation
- How to add custom tools

**4.5 — Final checks**
- `go build ./...` clean
- `go test -race ./...` all pass
- `golangci-lint run` clean
- CLI: `toolreg list`, `toolreg invoke`, `toolreg export` all work
- Fresh clone → build → run works

---

## Commit Plan

1. `feat: scaffold project with JSON Schema types and builder`
2. `feat: add schema validator with type checking and constraints`
3. `feat: add tool definition type and handler interface`
4. `feat: add registry with register, unregister, get, list`
5. `feat: add discovery search by name, tags, category`
6. `feat: add YAML/JSON file loader for tool definitions`
7. `feat: add invoker with schema validation before execution`
8. `feat: add middleware chain with logging, timeout, retry, circuit breaker`
9. `feat: add export to OpenAI, Anthropic, and MCP formats`
10. `feat: add CLI with list, describe, invoke, validate, export`
11. `feat: add example tool definitions and built-in tools`
12. `docs: add README with API reference and format examples`
13. `chore: final lint pass and cleanup`
