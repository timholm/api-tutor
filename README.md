# api-tutor

A CLI tool that ingests private library source code and generates high-quality training examples for fine-tuning LLMs.

## What it does

Enterprise developers can't effectively use AI coding assistants with internal APIs — LLMs have never seen those APIs and hallucinate nonexistent methods. api-tutor solves this by analyzing your private library source code and generating synthetic training examples using graph-based API usage patterns. The output is ready-to-use training data for LoRA fine-tuning or few-shot context packs.

## Install

```bash
go install github.com/timholm/api-tutor@latest
```

## Usage

Parse a Go library and extract all exported APIs:

```bash
api-tutor learn ./my-sdk
```

This analyzes the library structure, extracts function signatures, types, and methods, and stores the API graph in a local database.

Customize LLM provider and synthesis parameters:

```bash
api-tutor learn ./my-sdk \
  --provider ollama \
  --model llama3.2 \
  --max-examples 500 \
  --min-quality 0.5
```

## API

### Parser Package

**Language Detection**
```go
func DetectLanguage(path string) Language
```
Identifies the programming language of a source file by extension.

**File Parsing**
```go
func ParseFile(path string) (*ParseResult, error)
func ParseDir(dir string) (*ParseResult, error)
func ParsePath(path string) (*ParseResult, error)
```
Parses a single file, directory recursively, or either (auto-detect). Returns `ParseResult` containing `Entities` (slice of `APIEntity`) and `Errors`.

**APIEntity Structure**
```go
type APIEntity struct {
	ID         string      // Unique identifier
	Name       string      // Function/type name
	Package    string      // Package/module name
	Receiver   string      // Type receiver (for methods)
	Signature  string      // Function signature
	DocString  string      // Documentation comment
	Parameters []Parameter // Function parameters
	Returns    []string    // Return types
	Language   Language    // go, python, typescript, etc.
	FilePath   string      // Source file path
	Kind       EntityKind  // function, method, type, interface, constant, variable
	IsExported bool        // Whether exported/public
}
```

**Parameter Structure**
```go
type Parameter struct {
	Name     string // Parameter name
	Type     string // Type annotation
	Required bool   // Whether parameter is required
	Default  string // Default value (if any)
	Doc      string // Parameter documentation
}
```

### Config Package

**Configuration Loading**
```go
func Load(path string) (*Config, error)
func Defaults() *Config
```
`Load()` reads JSON config from `~/.api-tutor.json` or `.api-tutor.json` (in that order), falling back to defaults. Environment variables override config file values.

**Config Structure**
```go
type Config struct {
	LLM    LLMConfig    // LLM provider settings
	Store  StoreConfig  // Database storage
	Synth  SynthConfig  // Synthesis parameters
	Server ServerConfig // HTTP server settings
}
```

**Supported LLM Providers**
- `ollama`: Local via Ollama (default)
- `openai`: OpenAI API
- `anthropic`: Anthropic API

**Environment Variables**
- `OPENAI_API_KEY`: OpenAI API key
- `ANTHROPIC_API_KEY`: Anthropic API key
- `API_TUTOR_DB`: SQLite database path
- `API_TUTOR_MODEL`: Override configured model name

## Architecture

**Parser** (`internal/parser/`)
- Language detection and pluggable parser registry
- Go parser uses the standard `go/ast` and `go/doc` packages for accurate AST analysis
- Python parser uses regex-based extraction for simplicity
- Each parser extracts functions, types, methods, constants, and variables with full signatures and docstrings

**Config** (`internal/config/`)
- JSON configuration with sensible defaults
- Supports Ollama, OpenAI, and Anthropic LLM backends
- Environment variable overrides for CI/CD integration
- Configurable synthesis parameters (quality thresholds, cluster size, diversity)

**Key Files**
- `internal/parser/parser.go`: Parser registry and dispatcher
- `internal/parser/golang.go`: Go AST-based parser
- `internal/parser/python.go`: Python regex-based parser
- `internal/parser/types.go`: APIEntity, Parameter, and Language type definitions
- `internal/config/config.go`: Configuration loading and defaults

## References

- [PriCoder: A Training Paradigm for Autonomous Code Generation with Entity-oriented Graphs](https://arxiv.org/abs/2312.07816) — Graph-based synthetic data generation technique for API-aware code synthesis
- [How Can We Know What Code Models Don't Know?](https://arxiv.org/abs/2603.15159) — Foundation research on training data quality for API correctness

## License

MIT
