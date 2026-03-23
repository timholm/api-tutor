# api-tutor

## Overview

api-tutor is a command-line tool for analyzing private library source code and extracting API information for training LLM fine-tuning datasets. Given a directory of Go, Python, or TypeScript code, it parses functions, types, methods, and generates a structured representation of the API surface. The tool stores metadata in a local SQLite database and can synthesize diverse training examples using configured LLM backends (Ollama, OpenAI, Anthropic).

## Quick Start

```bash
# Build
go build -o bin/api-tutor ./...

# Test
go test ./...

# Parse a library
./bin/api-tutor learn ./my-sdk
```

## Key Files

| File | Purpose |
|------|---------|
| `internal/parser/parser.go` | Parser registry and dispatch logic; `ParsePath()` is the main entry point |
| `internal/parser/golang.go` | Go language parser using go/ast; extracts functions, types, methods, constants, variables |
| `internal/parser/python.go` | Python language parser using regex; supports classes, functions, type annotations, docstrings |
| `internal/parser/types.go` | Core type definitions: `APIEntity`, `Parameter`, `Language`, `EntityKind`, `ParseResult`, `ParseError` |
| `internal/config/config.go` | Configuration management: JSON file loading, environment variable overrides, defaults for LLM and synthesis settings |

## How to Extend

**Add a new language parser:**
1. Create `internal/parser/{lang}.go` implementing `Parser` interface
2. Add `Language` constant to `types.go`
3. Implement `Language()` and `ParseFile()` methods
4. Call `Register()` in `init()` with file extensions
5. Return `ParseResult` with `Entities` slice and any `Errors`

**Add configuration options:**
1. Add field to relevant struct in `internal/config/config.go` (e.g., `SynthConfig`)
2. Update `Defaults()` function
3. Update `applyEnv()` to read environment variables if needed

**Modify parsing behavior:**
1. Edit the appropriate parser (`golang.go`, `python.go`, etc.)
2. Add entity extraction logic to `ParseFile()`
3. Ensure `APIEntity` is fully populated (Name, Package, Signature, DocString, Kind, IsExported)

## Testing

**Run all tests:**
```bash
go test ./...
```

**Run specific package:**
```bash
go test ./internal/parser
```

**Test a specific parser:**
Create a test file with sample code and use `ParseFile()` to verify extraction. Check:
- `ParseResult.Entities` has correct count and types
- Each entity has correct Name, Kind, IsExported, Signature
- DocStrings are extracted properly
- Parameters and Returns are parsed correctly

**Test patterns:**
- Use table-driven tests for multiple entity types and edge cases
- Test exported vs. unexported entities
- Test methods vs. functions
- Test various parameter types (variadic, pointers, interfaces, etc.)
