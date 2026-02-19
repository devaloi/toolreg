# Build toolreg — JSON Schema Tool Registry for AI Agents

You are building a **portfolio project** for a Senior AI Engineer's public GitHub. It must be impressive, clean, and production-grade. Read these docs before writing any code:

1. **`A08-go-tool-registry.md`** — Complete project spec: architecture, phases, JSON Schema validation, registry, discovery, middleware, export formats, CLI, commit plan. This is your primary blueprint. Follow it phase by phase.
2. **`github-portfolio.md`** — Portfolio goals and Definition of Done (Level 1 + Level 2). Understand the quality bar.
3. **`github-portfolio-checklist.md`** — Pre-publish checklist. Every item must pass before you're done.

---

## Instructions

### Read first, build second
Read all three docs completely before writing a single line of code. Understand the JSON Schema validation engine, the tool registry with discovery, the middleware chain for invocation, and the multi-format export system (OpenAI, Anthropic, MCP).

### Follow the phases in order
The project spec has 4 phases. Do them in order:
1. **Schema & Tool Types** — project setup, JSON Schema type system with builder API, schema validator with constraint checking, tool definition type with handler interface
2. **Registry & Discovery** — core registry (register, unregister, get, list), discovery search by name/tags/category, YAML/JSON file loader
3. **Invocation & Middleware** — invoker with pre-invocation schema validation, middleware chain (logging, timeout, retry, circuit breaker)
4. **Export, CLI & Polish** — multi-format export (OpenAI, Anthropic, MCP), CLI with subcommands, example tools, comprehensive README

### Commit frequently
Follow the commit plan in the spec. Use **conventional commits**. Each commit should be a logical unit.

### Quality non-negotiables
- **JSON Schema validation is the core feature.** Parameters must be validated against the tool's schema before invocation. The validator must handle: required fields, type checking, enum values, min/max, pattern regex. Collect all errors, don't stop at first.
- **Multi-format export must be accurate.** The OpenAI, Anthropic, and MCP export formats must match their official specs exactly. Test by comparing output against real API examples.
- **Tool definitions in YAML are first-class.** Simple tools should be definable in YAML without writing any Go code. The file loader parses and validates them.
- **Middleware follows standard Go patterns.** `func(next InvokeFunc) InvokeFunc` — composable, orderable, testable. The circuit breaker must track state (closed → open → half-open).
- **Discovery search is useful.** Fuzzy name matching, tag filtering, category filtering. An agent should be able to find relevant tools without knowing exact names.
- **CLI is the demo.** `toolreg list`, `toolreg invoke calculator '{"a":1,"b":2}'`, `toolreg export --format=openai` — these must all work and produce clean output.
- **Lint clean.** `golangci-lint run` and `go vet` must pass with zero warnings.
- **No Docker.** Just `go build` and `go install`.

### What NOT to do
- Don't use a full JSON Schema library. Implement the subset needed (types, required, enum, min/max, pattern). This shows you understand the spec.
- Don't hardcode tool definitions in Go code. Tools should be loadable from YAML/JSON files.
- Don't skip the circuit breaker middleware. It's a key production pattern that demonstrates systems thinking.
- Don't make the CLI output ugly. Use clean formatting, proper indentation for JSON output, and helpful error messages.
- Don't leave `// TODO` or `// FIXME` comments anywhere.
- Don't commit API keys or real service endpoints in example tools.

---

## GitHub Username

The GitHub username is **devaloi**. For Go module paths, use `github.com/devaloi/toolreg`. All internal imports must use this module path.

## Start

Read the three docs. Then begin Phase 1 from `A08-go-tool-registry.md`.
