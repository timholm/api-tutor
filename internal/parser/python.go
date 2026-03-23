package parser

import (
	"bufio"
	"os"
	"regexp"
	"strings"
)

func init() {
	Register([]string{".py"}, &PythonParser{})
}

// PythonParser parses Python source files using regex-based extraction.
type PythonParser struct{}

func (p *PythonParser) Language() Language { return LangPython }

var (
	pyFuncRe   = regexp.MustCompile(`^(\s*)def\s+(\w+)\s*\(([^)]*)\)\s*(?:->\s*([^:]+))?\s*:`)
	pyClassRe  = regexp.MustCompile(`^(\s*)class\s+(\w+)\s*(?:\(([^)]*)\))?\s*:`)
	pyDocRe    = regexp.MustCompile(`^\s*"""`)
	pyDocEndRe = regexp.MustCompile(`"""\s*$`)
	pyDecoRe   = regexp.MustCompile(`^\s*@`)
)

func (p *PythonParser) ParseFile(path string) (*ParseResult, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	lines := []string{}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	// Determine module name from path.
	module := moduleFromPath(path)
	result := &ParseResult{}

	currentClass := ""
	i := 0
	for i < len(lines) {
		line := lines[i]

		// Track class context (top-level only for simplicity).
		if m := pyClassRe.FindStringSubmatch(line); m != nil {
			indent := len(m[1])
			if indent == 0 {
				currentClass = m[2]
				entity := &APIEntity{
					ID:         entityID(module, m[2], path),
					Name:       m[2],
					Package:    module,
					Language:   LangPython,
					FilePath:   path,
					Kind:       KindType,
					IsExported: !strings.HasPrefix(m[2], "_"),
					Signature:  "class " + m[2],
				}
				// Look for docstring.
				if i+1 < len(lines) {
					doc, skip := extractPyDocstring(lines, i+1)
					if doc != "" {
						entity.DocString = doc
						i += skip
					}
				}
				result.Entities = append(result.Entities, entity)
			}
			i++
			continue
		}

		// Match function definitions.
		if m := pyFuncRe.FindStringSubmatch(line); m != nil {
			indent := len(m[1])
			name := m[2]
			paramsStr := m[3]
			returnType := strings.TrimSpace(m[4])

			kind := KindFunction
			recv := ""
			if indent > 0 && currentClass != "" {
				kind = KindMethod
				recv = currentClass
			} else if indent == 0 {
				currentClass = "" // reset class context at top-level func
			}

			params := parsePyParams(paramsStr)

			sig := "def " + name + "(" + paramsStr + ")"
			if returnType != "" {
				sig += " -> " + returnType
			}

			entity := &APIEntity{
				ID:         entityID(module, recv+"."+name, path),
				Name:       name,
				Package:    module,
				Receiver:   recv,
				Signature:  sig,
				Language:   LangPython,
				FilePath:   path,
				Kind:       kind,
				IsExported: !strings.HasPrefix(name, "_"),
				Parameters: params,
			}
			if returnType != "" {
				entity.Returns = []string{returnType}
			}

			// Look for docstring on next line.
			if i+1 < len(lines) {
				doc, skip := extractPyDocstring(lines, i+1)
				if doc != "" {
					entity.DocString = doc
					i += skip
				}
			}

			result.Entities = append(result.Entities, entity)
		}

		i++
	}

	return result, nil
}

// extractPyDocstring reads a triple-quoted docstring starting at line i.
// Returns the cleaned docstring and the number of additional lines consumed.
func extractPyDocstring(lines []string, i int) (string, int) {
	if i >= len(lines) {
		return "", 0
	}
	trimmed := strings.TrimSpace(lines[i])
	if !strings.HasPrefix(trimmed, `"""`) && !strings.HasPrefix(trimmed, `'''`) {
		return "", 0
	}

	quote := `"""`
	if strings.HasPrefix(trimmed, `'''`) {
		quote = `'''`
	}

	content := strings.TrimPrefix(trimmed, quote)
	// Single-line docstring.
	if strings.HasSuffix(content, quote) && len(content) > len(quote) {
		return strings.TrimSuffix(content, quote), 1
	}
	if content == quote {
		return "", 1
	}

	// Multi-line docstring.
	var parts []string
	if content != "" {
		parts = append(parts, content)
	}
	consumed := 1
	for j := i + 1; j < len(lines); j++ {
		consumed++
		t := strings.TrimSpace(lines[j])
		if strings.HasSuffix(t, quote) {
			last := strings.TrimSuffix(t, quote)
			if last != "" {
				parts = append(parts, last)
			}
			break
		}
		parts = append(parts, t)
	}

	return strings.Join(parts, " "), consumed
}

// parsePyParams parses a Python parameter string into []Parameter.
func parsePyParams(s string) []Parameter {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	var params []Parameter
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" || part == "self" || part == "cls" {
			continue
		}

		p := Parameter{Required: true}
		// Handle default values.
		if idx := strings.Index(part, "="); idx >= 0 {
			p.Default = strings.TrimSpace(part[idx+1:])
			part = strings.TrimSpace(part[:idx])
			p.Required = false
		}
		// Handle type annotation.
		if idx := strings.Index(part, ":"); idx >= 0 {
			p.Type = strings.TrimSpace(part[idx+1:])
			p.Name = strings.TrimSpace(part[:idx])
		} else {
			p.Name = strings.TrimPrefix(part, "*")
			p.Name = strings.TrimPrefix(p.Name, "*")
		}

		if p.Name != "" {
			params = append(params, p)
		}
	}
	return params
}

// moduleFromPath converts a file path to a Python module name.
func moduleFromPath(path string) string {
	// Remove .py extension and convert path separators to dots.
	base := strings.TrimSuffix(path, ".py")
	parts := strings.Split(base, "/")
	if len(parts) > 0 {
		return parts[len(parts)-1]
	}
	return base
}
