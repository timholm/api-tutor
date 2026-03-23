package parser

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Parser is the interface that language-specific parsers implement.
type Parser interface {
	Language() Language
	ParseFile(path string) (*ParseResult, error)
}

// registry maps file extensions to language parsers.
var registry = map[string]Parser{}

// Register adds a parser to the registry.
func Register(exts []string, p Parser) {
	for _, ext := range exts {
		registry[ext] = p
	}
}

// DetectLanguage returns the Language for a given file based on its extension.
func DetectLanguage(path string) Language {
	ext := strings.ToLower(filepath.Ext(path))
	if p, ok := registry[ext]; ok {
		return p.Language()
	}
	return LangUnknown
}

// ParseFile parses a single source file and returns its API entities.
func ParseFile(path string) (*ParseResult, error) {
	ext := strings.ToLower(filepath.Ext(path))
	p, ok := registry[ext]
	if !ok {
		return &ParseResult{}, nil
	}
	return p.ParseFile(path)
}

// ParseDir recursively parses all source files in a directory and returns
// all discovered API entities across all files.
func ParseDir(dir string) (*ParseResult, error) {
	result := &ParseResult{}

	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			// Skip hidden and vendor directories.
			name := d.Name()
			if name != "." && (strings.HasPrefix(name, ".") || name == "vendor" || name == "node_modules" || name == "__pycache__") {
				return filepath.SkipDir
			}
			return nil
		}

		ext := strings.ToLower(filepath.Ext(path))
		p, ok := registry[ext]
		if !ok {
			return nil
		}

		fr, err := p.ParseFile(path)
		if err != nil {
			result.Errors = append(result.Errors, ParseError{
				File:    path,
				Message: err.Error(),
			})
			return nil
		}

		result.Entities = append(result.Entities, fr.Entities...)
		result.Errors = append(result.Errors, fr.Errors...)
		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("walking %s: %w", dir, err)
	}

	return result, nil
}

// ParsePath parses a file or directory.
func ParsePath(path string) (*ParseResult, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if info.IsDir() {
		return ParseDir(path)
	}
	return ParseFile(path)
}
