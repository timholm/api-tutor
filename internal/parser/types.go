package parser

// Language identifies the programming language of a source file.
type Language string

const (
	LangGo         Language = "go"
	LangPython     Language = "python"
	LangTypeScript Language = "typescript"
	LangUnknown    Language = "unknown"
)

// EntityKind classifies the type of an API entity.
type EntityKind string

const (
	KindFunction  EntityKind = "function"
	KindMethod    EntityKind = "method"
	KindType      EntityKind = "type"
	KindInterface EntityKind = "interface"
	KindConstant  EntityKind = "constant"
	KindVariable  EntityKind = "variable"
)

// Parameter describes a single function/method parameter.
type Parameter struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Required bool   `json:"required"`
	Default  string `json:"default,omitempty"`
	Doc      string `json:"doc,omitempty"`
}

// APIEntity represents a single exported API element (function, type, method, etc.)
// extracted from source code.
type APIEntity struct {
	ID         string      `json:"id"`
	Name       string      `json:"name"`
	Package    string      `json:"package"`
	Receiver   string      `json:"receiver,omitempty"` // for methods: receiver type name
	Signature  string      `json:"signature"`
	DocString  string      `json:"doc_string,omitempty"`
	Parameters []Parameter `json:"parameters,omitempty"`
	Returns    []string    `json:"returns,omitempty"`
	Language   Language    `json:"language"`
	FilePath   string      `json:"file_path"`
	Kind       EntityKind  `json:"kind"`
	IsExported bool        `json:"is_exported"`
}

// QualifiedName returns the fully qualified name (package.Name or Receiver.Name for methods).
func (e *APIEntity) QualifiedName() string {
	if e.Receiver != "" {
		return e.Receiver + "." + e.Name
	}
	if e.Package != "" {
		return e.Package + "." + e.Name
	}
	return e.Name
}

// ParseResult holds the output of parsing a single file or directory.
type ParseResult struct {
	Entities []*APIEntity
	Errors   []ParseError
}

// ParseError represents a non-fatal error encountered during parsing.
type ParseError struct {
	File    string
	Line    int
	Message string
}

func (e ParseError) Error() string {
	if e.Line > 0 {
		return e.File + ":" + itoa(e.Line) + ": " + e.Message
	}
	return e.File + ": " + e.Message
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	buf := make([]byte, 0, 10)
	for n > 0 {
		buf = append([]byte{byte('0' + n%10)}, buf...)
		n /= 10
	}
	return string(buf)
}
