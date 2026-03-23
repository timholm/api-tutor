package parser

import (
	"fmt"
	"go/ast"
	"go/doc"
	"go/parser"
	"go/token"
	"strings"
)

func init() {
	Register([]string{".go"}, &GoParser{})
}

// GoParser parses Go source files using the standard go/ast package.
type GoParser struct{}

func (g *GoParser) Language() Language { return LangGo }

func (g *GoParser) ParseFile(path string) (*ParseResult, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("parsing %s: %w", path, err)
	}

	pkgName := f.Name.Name
	result := &ParseResult{}

	// Use go/doc to get cleaned-up doc comments.
	pkg := &ast.Package{
		Name:  pkgName,
		Files: map[string]*ast.File{path: f},
	}
	docPkg := doc.New(pkg, ".", doc.AllDecls)

	// Process functions.
	for _, fn := range docPkg.Funcs {
		entity := g.parseFunc(fn, pkgName, path, fset)
		result.Entities = append(result.Entities, entity)
	}

	// Process types (and their methods).
	for _, typ := range docPkg.Types {
		// The type itself.
		typeEntity := g.parseType(typ, pkgName, path, fset)
		result.Entities = append(result.Entities, typeEntity)

		// Constructor-like functions associated with the type.
		for _, fn := range typ.Funcs {
			entity := g.parseFunc(fn, pkgName, path, fset)
			result.Entities = append(result.Entities, entity)
		}

		// Methods on the type.
		for _, meth := range typ.Methods {
			entity := g.parseMethod(meth, typ.Name, pkgName, path, fset)
			result.Entities = append(result.Entities, entity)
		}
	}

	// Process package-level variables and constants.
	for _, v := range docPkg.Vars {
		for _, name := range v.Names {
			if ast.IsExported(name) {
				result.Entities = append(result.Entities, &APIEntity{
					ID:         entityID(pkgName, name, path),
					Name:       name,
					Package:    pkgName,
					Signature:  name,
					DocString:  v.Doc,
					Language:   LangGo,
					FilePath:   path,
					Kind:       KindVariable,
					IsExported: true,
				})
			}
		}
	}

	for _, c := range docPkg.Consts {
		for _, name := range c.Names {
			if ast.IsExported(name) {
				result.Entities = append(result.Entities, &APIEntity{
					ID:         entityID(pkgName, name, path),
					Name:       name,
					Package:    pkgName,
					Signature:  name,
					DocString:  c.Doc,
					Language:   LangGo,
					FilePath:   path,
					Kind:       KindConstant,
					IsExported: true,
				})
			}
		}
	}

	return result, nil
}

func (g *GoParser) parseFunc(fn *doc.Func, pkg, path string, fset *token.FileSet) *APIEntity {
	entity := &APIEntity{
		ID:         entityID(pkg, fn.Name, path),
		Name:       fn.Name,
		Package:    pkg,
		DocString:  strings.TrimSpace(fn.Doc),
		Language:   LangGo,
		FilePath:   path,
		Kind:       KindFunction,
		IsExported: ast.IsExported(fn.Name),
	}

	if fn.Decl != nil {
		entity.Signature = funcSignature(fn.Decl, fset)
		entity.Parameters = extractParams(fn.Decl.Type.Params)
		entity.Returns = extractResults(fn.Decl.Type.Results)
	}

	return entity
}

func (g *GoParser) parseMethod(meth *doc.Func, recv, pkg, path string, fset *token.FileSet) *APIEntity {
	entity := &APIEntity{
		ID:         entityID(pkg, recv+"."+meth.Name, path),
		Name:       meth.Name,
		Package:    pkg,
		Receiver:   recv,
		DocString:  strings.TrimSpace(meth.Doc),
		Language:   LangGo,
		FilePath:   path,
		Kind:       KindMethod,
		IsExported: ast.IsExported(meth.Name),
	}

	if meth.Decl != nil {
		entity.Signature = funcSignature(meth.Decl, fset)
		entity.Parameters = extractParams(meth.Decl.Type.Params)
		entity.Returns = extractResults(meth.Decl.Type.Results)
	}

	return entity
}

func (g *GoParser) parseType(typ *doc.Type, pkg, path string, fset *token.FileSet) *APIEntity {
	return &APIEntity{
		ID:         entityID(pkg, typ.Name, path),
		Name:       typ.Name,
		Package:    pkg,
		DocString:  strings.TrimSpace(typ.Doc),
		Language:   LangGo,
		FilePath:   path,
		Kind:       KindType,
		IsExported: ast.IsExported(typ.Name),
		Signature:  "type " + typ.Name,
	}
}

// funcSignature renders a FuncDecl's signature as a string.
func funcSignature(decl *ast.FuncDecl, fset *token.FileSet) string {
	if decl == nil || decl.Type == nil {
		return ""
	}
	var b strings.Builder
	b.WriteString("func ")

	if decl.Recv != nil && len(decl.Recv.List) > 0 {
		b.WriteString("(")
		b.WriteString(fieldListToString(decl.Recv))
		b.WriteString(") ")
	}

	b.WriteString(decl.Name.Name)
	b.WriteString("(")
	b.WriteString(fieldListToString(decl.Type.Params))
	b.WriteString(")")

	if decl.Type.Results != nil && decl.Type.Results.NumFields() > 0 {
		if decl.Type.Results.NumFields() == 1 {
			b.WriteString(" ")
			b.WriteString(fieldListToString(decl.Type.Results))
		} else {
			b.WriteString(" (")
			b.WriteString(fieldListToString(decl.Type.Results))
			b.WriteString(")")
		}
	}

	return b.String()
}

// fieldListToString converts an ast.FieldList to a compact string representation.
func fieldListToString(fl *ast.FieldList) string {
	if fl == nil {
		return ""
	}
	parts := make([]string, 0, len(fl.List))
	for _, field := range fl.List {
		typ := exprToString(field.Type)
		if len(field.Names) == 0 {
			parts = append(parts, typ)
		} else {
			names := make([]string, len(field.Names))
			for i, n := range field.Names {
				names[i] = n.Name
			}
			parts = append(parts, strings.Join(names, ", ")+" "+typ)
		}
	}
	return strings.Join(parts, ", ")
}

// exprToString renders an ast.Expr as a string.
func exprToString(expr ast.Expr) string {
	if expr == nil {
		return ""
	}
	switch e := expr.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.StarExpr:
		return "*" + exprToString(e.X)
	case *ast.ArrayType:
		if e.Len == nil {
			return "[]" + exprToString(e.Elt)
		}
		return "[...]" + exprToString(e.Elt)
	case *ast.MapType:
		return "map[" + exprToString(e.Key) + "]" + exprToString(e.Value)
	case *ast.SelectorExpr:
		return exprToString(e.X) + "." + e.Sel.Name
	case *ast.InterfaceType:
		return "interface{}"
	case *ast.Ellipsis:
		return "..." + exprToString(e.Elt)
	case *ast.FuncType:
		return "func(" + fieldListToString(e.Params) + ")"
	case *ast.ChanType:
		switch e.Dir {
		case ast.SEND:
			return "chan<- " + exprToString(e.Value)
		case ast.RECV:
			return "<-chan " + exprToString(e.Value)
		default:
			return "chan " + exprToString(e.Value)
		}
	case *ast.ParenExpr:
		return "(" + exprToString(e.X) + ")"
	default:
		return fmt.Sprintf("%T", expr)
	}
}

// extractParams converts a parameter FieldList to []Parameter.
func extractParams(fl *ast.FieldList) []Parameter {
	if fl == nil {
		return nil
	}
	var params []Parameter
	for _, field := range fl.List {
		typ := exprToString(field.Type)
		_, isEllipsis := field.Type.(*ast.Ellipsis)
		if len(field.Names) == 0 {
			params = append(params, Parameter{
				Type:     typ,
				Required: !isEllipsis,
			})
		} else {
			for _, n := range field.Names {
				params = append(params, Parameter{
					Name:     n.Name,
					Type:     typ,
					Required: !isEllipsis,
				})
			}
		}
	}
	return params
}

// extractResults converts a result FieldList to []string.
func extractResults(fl *ast.FieldList) []string {
	if fl == nil {
		return nil
	}
	var results []string
	for _, field := range fl.List {
		results = append(results, exprToString(field.Type))
	}
	return results
}

// entityID creates a stable identifier for an API entity.
func entityID(pkg, name, path string) string {
	// Use package + name as the canonical ID (path can vary by checkout location).
	return pkg + "." + name
}
