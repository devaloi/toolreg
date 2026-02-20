# toolreg

[![CI](https://github.com/devaloi/toolreg/actions/workflows/ci.yml/badge.svg)](https://github.com/devaloi/toolreg/actions/workflows/ci.yml)
[![Go](https://img.shields.io/badge/Go-1.25-blue.svg)](https://go.dev/)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

A JSON Schema-based tool registry for AI agent tool management — register, validate, discover, and invoke tools with schema validation and multi-format export.

## Features

- **JSON Schema validation** — parameters validated against schemas before invocation
- **Multi-format export** — OpenAI, Anthropic, and MCP tool formats from a single registry
- **Discovery** — search by tags, filter by category, fuzzy name matching
- **Middleware chain** — logging, timeout, retry, circuit breaker
- **YAML/JSON definitions** — define tools in static files, load on startup
- **CLI** — list, invoke, validate, and export tools from the terminal

## Install

```bash
go install github.com/devaloi/toolreg/cmd/toolreg@latest
```

Or build from source:

```bash
git clone https://github.com/devaloi/toolreg.git
cd toolreg
make build
```

## Prerequisites

- Go 1.26+

## Quick Start

### Define a tool in YAML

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
    a:
      type: number
    b:
      type: number
  required: [operation, a, b]
```

### Use the CLI

```bash
# List all tools
toolreg list

# Invoke a tool
toolreg invoke calculator '{"operation":"add","a":2,"b":3}'

# Validate parameters
toolreg validate calculator '{"operation":"add","a":2,"b":3}'

# Export to OpenAI format
toolreg export --format=openai

# Export to MCP format
toolreg export --format=mcp

# Load tool definitions from a directory
toolreg load ./tools/
```

### Use as a library

```go
package main

import (
    "context"
    "fmt"
    "log"
    "os"
    "time"

    "github.com/devaloi/toolreg/internal/export"
    "github.com/devaloi/toolreg/internal/invoke"
    "github.com/devaloi/toolreg/internal/registry"
    "github.com/devaloi/toolreg/internal/schema"
    "github.com/devaloi/toolreg/internal/tool"
)

func main() {
    reg := registry.New()

    // Register a tool with a handler
    calcSchema := schema.Object().
        Property("operation", schema.String().Enum("add", "subtract").Build()).
        Property("a", schema.Number().Build()).
        Property("b", schema.Number().Build()).
        Required("operation", "a", "b").
        Build()

    _ = reg.Register(tool.Tool{
        Name:        "calculator",
        Description: "Basic arithmetic",
        Category:    "math",
        Tags:        []string{"math"},
        Parameters:  calcSchema,
        Handler: tool.HandlerFunc(func(_ context.Context, params map[string]any) (*tool.Result, error) {
            a, _ := params["a"].(float64)
            b, _ := params["b"].(float64)
            return tool.NewResult(a + b), nil
        }),
    })

    // Search for tools
    tools := reg.Search(registry.Query{Tags: []string{"math"}})
    fmt.Printf("Found %d tools\n", len(tools))

    // Invoke with validation
    inv := invoke.New(reg)
    inv.Use(invoke.LoggingMiddleware(log.New(os.Stdout, "", 0)))
    inv.Use(invoke.TimeoutMiddleware(5 * time.Second))

    result, err := inv.Invoke(context.Background(), "calculator", map[string]any{
        "operation": "add",
        "a":         2.0,
        "b":         3.0,
    })
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println("Result:", result.Output)

    // Export to multiple formats
    openai := export.ToOpenAI(reg.List())
    mcp := export.ToMCP(reg.List())
    anthropic := export.ToAnthropic(reg.List())
    fmt.Printf("Exported: %d OpenAI, %d MCP, %d Anthropic\n",
        len(openai), len(mcp), len(anthropic))
}
```

## API Reference

### Registry

```go
reg := registry.New()
reg.Register(tool)          // Add a tool (validates uniqueness)
reg.Unregister("name")      // Remove a tool
tool, err := reg.Get("name") // Get by exact name
tools := reg.List()          // List all tools (sorted)
```

### Discovery

```go
results := reg.Search(registry.Query{
    Name:     "calc",           // Fuzzy substring match
    Tags:     []string{"math"}, // Match any tag
    Category: "math",           // Exact match
})
```

### Schema Builder

```go
s := schema.Object().
    Property("name", schema.String().MinLength(1).MaxLength(100).Build()).
    Property("age", schema.Integer().Minimum(0).Maximum(150).Build()).
    Property("email", schema.String().PatternMatch(`^[^@]+@[^@]+$`).Build()).
    Property("tags", schema.Array().Items(schema.String().Build()).Build()).
    Required("name", "age").
    Build()
```

### Invocation & Middleware

```go
inv := invoke.New(reg)
inv.Use(invoke.LoggingMiddleware(logger))
inv.Use(invoke.TimeoutMiddleware(5 * time.Second))
inv.Use(invoke.RetryMiddleware(3))
inv.Use(invoke.CircuitBreakerMiddleware(5, 30*time.Second))

result, err := inv.Invoke(ctx, "calculator", params)
```

### Export Formats

```go
openai := export.ToOpenAI(tools)       // OpenAI function calling format
anthropic := export.ToAnthropic(tools)  // Anthropic tool_use format
mcp := export.ToMCP(tools)              // MCP tool format
```

## CLI Reference

| Command | Description |
|---------|-------------|
| `toolreg list` | List all registered tools |
| `toolreg list --category=math` | Filter by category |
| `toolreg list --tags=math,compute` | Filter by tags |
| `toolreg describe <name>` | Show tool schema details |
| `toolreg invoke <name> '<json>'` | Invoke a tool |
| `toolreg validate <name> '<json>'` | Validate parameters |
| `toolreg export --format=openai` | Export in OpenAI format |
| `toolreg export --format=anthropic` | Export in Anthropic format |
| `toolreg export --format=mcp` | Export in MCP format |
| `toolreg load <dir>` | Load and validate definitions |

## Tool Definition Format

Tools can be defined in YAML or JSON files:

```yaml
name: my-tool
description: What the tool does
category: category-name
tags: [tag1, tag2]
parameters:
  type: object
  properties:
    param1:
      type: string
      description: Parameter description
      enum: [option1, option2]
    param2:
      type: number
      minimum: 0
      maximum: 100
  required: [param1]
```

### Supported Schema Constraints

| Type | Constraints |
|------|------------|
| `string` | `enum`, `minLength`, `maxLength`, `pattern` |
| `number` | `enum`, `minimum`, `maximum` |
| `integer` | `enum`, `minimum`, `maximum` |
| `boolean` | — |
| `array` | `items` (schema for array elements) |
| `object` | `properties`, `required` |

## Running Tests

```bash
make test
```

## License

[MIT](LICENSE)
