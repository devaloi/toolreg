// Package main provides the toolreg CLI.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/devaloi/toolreg/internal/export"
	"github.com/devaloi/toolreg/internal/invoke"
	"github.com/devaloi/toolreg/internal/loader"
	"github.com/devaloi/toolreg/internal/registry"
	"github.com/devaloi/toolreg/internal/schema"
	"github.com/devaloi/toolreg/internal/tool"
)

const defaultToolsDir = "./tools/"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	cmd := os.Args[1]
	args := os.Args[2:]

	switch cmd {
	case "list":
		cmdList(args)
	case "describe":
		cmdDescribe(args)
	case "invoke":
		cmdInvoke(args)
	case "validate":
		cmdValidate(args)
	case "export":
		cmdExport(args)
	case "load":
		cmdLoad(args)
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", cmd)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Fprintln(os.Stderr, `usage: toolreg <command> [args]

commands:
  list       List registered tools
  describe   Show tool details
  invoke     Invoke a tool with JSON parameters
  validate   Validate parameters against a tool schema
  export     Export tools in OpenAI/Anthropic/MCP format
  load       Load and validate tool definitions from a directory`)
}

func buildRegistry(toolsDir string) *registry.Registry {
	reg := registry.New()
	registerBuiltins(reg)
	loadToolDir(reg, toolsDir)
	return reg
}

func registerBuiltins(reg *registry.Registry) {
	calcSchema := schema.Object().
		Property("operation", schema.String().
			Enum("add", "subtract", "multiply", "divide").
			Description("The arithmetic operation to perform").Build()).
		Property("a", schema.Number().Description("First operand").Build()).
		Property("b", schema.Number().Description("Second operand").Build()).
		Required("operation", "a", "b").
		Build()

	_ = reg.Register(tool.Tool{
		Name:        "calculator",
		Description: "Perform basic arithmetic operations",
		Category:    "math",
		Tags:        []string{"math", "compute", "arithmetic"},
		Parameters:  calcSchema,
		Handler:     loader.CalculatorHandler,
	})

	echoSchema := schema.Object().
		Property("message", schema.String().Description("Message to echo back").Build()).
		Required("message").
		Build()

	_ = reg.Register(tool.Tool{
		Name:        "echo",
		Description: "Return input as output",
		Category:    "utility",
		Tags:        []string{"utility", "test", "debug"},
		Parameters:  echoSchema,
		Handler:     loader.EchoHandler,
	})
}

func loadToolDir(reg *registry.Registry, dir string) {
	tools, err := loader.LoadDir(dir)
	if err != nil {
		return
	}
	for _, t := range tools {
		_ = reg.Register(t)
	}
}

func cmdList(args []string) {
	fs := flag.NewFlagSet("list", flag.ExitOnError)
	category := fs.String("category", "", "Filter by category")
	tags := fs.String("tags", "", "Filter by tags (comma-separated)")
	_ = fs.Parse(args)

	reg := buildRegistry(defaultToolsDir)

	var tools []tool.Tool
	if *category != "" || *tags != "" {
		q := registry.Query{Category: *category}
		if *tags != "" {
			q.Tags = strings.Split(*tags, ",")
		}
		tools = reg.Search(q)
	} else {
		tools = reg.List()
	}

	printJSON(tools)
}

func cmdDescribe(args []string) {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "usage: toolreg describe <tool-name>")
		os.Exit(1)
	}

	reg := buildRegistry(defaultToolsDir)
	t, err := reg.Get(args[0])
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	printJSON(t)
}

func cmdInvoke(args []string) {
	if len(args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: toolreg invoke <tool-name> '<json-params>'")
		os.Exit(1)
	}

	reg := buildRegistry(defaultToolsDir)
	inv := invoke.New(reg)

	var params map[string]any
	if err := json.Unmarshal([]byte(args[1]), &params); err != nil {
		fmt.Fprintf(os.Stderr, "error parsing JSON: %v\n", err)
		os.Exit(1)
	}

	result, err := inv.Invoke(context.Background(), args[0], params)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	printJSON(result)
}

func cmdValidate(args []string) {
	if len(args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: toolreg validate <tool-name> '<json-params>'")
		os.Exit(1)
	}

	reg := buildRegistry(defaultToolsDir)
	t, err := reg.Get(args[0])
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	var params map[string]any
	if err := json.Unmarshal([]byte(args[1]), &params); err != nil {
		fmt.Fprintf(os.Stderr, "error parsing JSON: %v\n", err)
		os.Exit(1)
	}

	if err := schema.Validate(t.Parameters, params); err != nil {
		printJSON(map[string]any{"valid": false, "errors": err.Error()})
		return
	}
	printJSON(map[string]any{"valid": true})
}

func cmdExport(args []string) {
	fs := flag.NewFlagSet("export", flag.ExitOnError)
	format := fs.String("format", "openai", "Export format: openai, anthropic, mcp")
	_ = fs.Parse(args)

	reg := buildRegistry(defaultToolsDir)
	tools := reg.List()

	switch *format {
	case "openai":
		printJSON(export.ToOpenAI(tools))
	case "anthropic":
		printJSON(export.ToAnthropic(tools))
	case "mcp":
		printJSON(export.ToMCP(tools))
	default:
		fmt.Fprintf(os.Stderr, "unknown format: %s (use openai, anthropic, mcp)\n", *format)
		os.Exit(1)
	}
}

func cmdLoad(args []string) {
	dir := defaultToolsDir
	if len(args) > 0 {
		dir = args[0]
	}

	tools, err := loader.LoadDir(dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("loaded %d tool(s) from %s\n", len(tools), dir)
	for _, t := range tools {
		fmt.Printf("  - %s: %s\n", t.Name, t.Description)
	}
}

func printJSON(v any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		fmt.Fprintf(os.Stderr, "error encoding JSON: %v\n", err)
		os.Exit(1)
	}
}
