// Package layout checks the parts of the file layout that golangci-lint's
// decorder, grouper and funcorder leave out: exported types before
// unexported ones in the type block, entities in entity.go, constructor
// names, and constructors, then methods, then functions, each exported before
// unexported.
package layout

import (
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"
)

const (
	doc = `check declaration order, where entities are declared, and constructor names

Inside a type (...) block, exported types come before unexported ones.
An entity, a struct with a field tagged db or gorm, is declared in a file
named entity.go together with its constructors and methods, and entity.go
declares nothing else; test files are exempt.
Functions come in this order: constructors, exported methods, unexported
methods, exported functions, unexported functions. A constructor is a
function named New, or New followed by an upper-case letter (new for
unexported ones), whose first result is a type of the package or a pointer
to one. The constructor of a type named after its package is New or
New<Suffix>, never New<Type>; any other type's is New<Type>[<Suffix>].`

	entityFile = "entity.go"

	constructor kind = iota
	exportedMethod
	unexportedMethod
	exportedFunction
	unexportedFunction
)

var (
	// Analyzer reports declarations out of order or in the wrong file, and
	// misnamed constructors.
	Analyzer = &analysis.Analyzer{
		Name: "layout",
		Doc:  doc,
		Run:  run,
	}

	// entityTags are the struct tag keys that make a struct an entity.
	entityTags = []string{"db", "gorm"}

	kindNames = [...]string{
		constructor:        "constructor",
		exportedMethod:     "exported method",
		unexportedMethod:   "unexported method",
		exportedFunction:   "exported function",
		unexportedFunction: "unexported function",
	}
)

type (
	// kind ranks a function declaration by where it belongs in the file.
	kind int

	// checker holds the package being analyzed.
	checker struct {
		pass    *analysis.Pass
		pkgName string
		// entities holds the names of the package's entities.
		entities map[string]bool
	}
)

func (k kind) String() string {
	return kindNames[k]
}

func (c checker) checkFile(file *ast.File) {
	var (
		last     kind
		lastName string
	)

	filename := c.pass.Fset.Position(file.Pos()).Filename
	entities := !strings.HasSuffix(filename, "_test.go")
	inEntityFile := filepath.Base(filename) == entityFile

	for _, decl := range file.Decls {
		switch decl := decl.(type) {
		case *ast.GenDecl:
			if decl.Tok == token.TYPE {
				c.checkTypeBlock(decl)

				if entities {
					c.checkEntities(decl, inEntityFile)
				}
			}
		case *ast.FuncDecl:
			k, owner := c.kindOf(decl)
			if entities {
				c.checkEntityFunc(decl, k, owner, inEntityFile)
			}

			if k < last {
				c.pass.Reportf(decl.Pos(), "%s %s should be declared before %s %s",
					k, decl.Name.Name, last, lastName)
			} else {
				last, lastName = k, decl.Name.Name
			}
		}
	}
}

func (c checker) checkTypeBlock(decl *ast.GenDecl) {
	var unexported string

	for _, spec := range decl.Specs {
		typeSpec, ok := spec.(*ast.TypeSpec)
		if !ok {
			continue
		}

		name := typeSpec.Name
		switch {
		case !name.IsExported() && unexported == "":
			unexported = name.Name
		case name.IsExported() && unexported != "":
			c.pass.Reportf(name.Pos(), "exported type %s should be declared before unexported type %s",
				name.Name, unexported)
		}
	}
}

// checkEntities reports entities declared outside entity.go and other types
// declared in it.
func (c checker) checkEntities(decl *ast.GenDecl, inEntityFile bool) {
	for _, spec := range decl.Specs {
		typeSpec, ok := spec.(*ast.TypeSpec)
		if !ok {
			continue
		}

		name := typeSpec.Name.Name
		switch entity := isEntity(typeSpec); {
		case entity && !inEntityFile:
			c.pass.Reportf(typeSpec.Pos(), "entity %s should be declared in %s", name, entityFile)
		case !entity && inEntityFile:
			c.pass.Reportf(typeSpec.Pos(), "type %s is not an entity and should not be declared in %s",
				name, entityFile)
		}
	}
}

// checkEntityFunc reports a constructor or method of an entity declared
// outside entity.go, and any other function declared in it.
func (c checker) checkEntityFunc(decl *ast.FuncDecl, k kind, owner string, inEntityFile bool) {
	switch entity := c.entities[owner]; {
	case entity && !inEntityFile:
		c.pass.Reportf(decl.Pos(), "%s %s of entity %s should be declared in %s",
			k, decl.Name.Name, owner, entityFile)
	case !entity && inEntityFile:
		c.pass.Reportf(decl.Pos(), "%s %s is not a constructor or method of an entity and should not be declared in %s",
			k, decl.Name.Name, entityFile)
	}
}

// kindOf returns the kind of decl and the type it belongs to: the receiver
// of a method, the type a constructor builds, or "" for a function.
func (c checker) kindOf(decl *ast.FuncDecl) (kind, string) {
	exported := decl.Name.IsExported()
	if decl.Recv != nil {
		if exported {
			return exportedMethod, c.receiverType(decl)
		}

		return unexportedMethod, c.receiverType(decl)
	}

	if typ := c.checkConstructor(decl); typ != "" {
		return constructor, typ
	}

	if exported {
		return exportedFunction, ""
	}

	return unexportedFunction, ""
}

// checkConstructor returns the type decl constructs, or "" when it is not a
// constructor, and reports whether its name follows the convention.
func (c checker) checkConstructor(decl *ast.FuncDecl) string {
	name := decl.Name.Name
	prefix, ok := constructorPrefix(name)
	if !ok {
		return ""
	}

	typ := c.constructedType(decl)
	if typ == "" {
		return ""
	}

	stutter := prefix + upperFirst(typ)
	if strings.EqualFold(typ, c.pkgName) {
		if suffix, ok := strings.CutPrefix(name, stutter); ok {
			c.pass.Reportf(decl.Name.Pos(),
				"constructor %s of %s should be named %s%s: the type has the package's name",
				name, typ, prefix, suffix)
		}

		return typ
	}

	if !strings.HasPrefix(name, stutter) {
		c.pass.Reportf(decl.Name.Pos(), "constructor %s of %s should be named %s%s",
			name, typ, stutter, strings.TrimPrefix(name, prefix))
	}

	return typ
}

// constructedType returns the name of the package type, or the type a
// pointer points to, that decl returns first, or "" if there is none.
func (c checker) constructedType(decl *ast.FuncDecl) string {
	fn, ok := c.pass.TypesInfo.Defs[decl.Name].(*types.Func)
	if !ok {
		return ""
	}

	results := fn.Signature().Results()
	if results.Len() == 0 {
		return ""
	}

	return c.localTypeName(results.At(0).Type())
}

// receiverType returns the name of the type of the receiver of decl.
func (c checker) receiverType(decl *ast.FuncDecl) string {
	fn, ok := c.pass.TypesInfo.Defs[decl.Name].(*types.Func)
	if !ok || fn.Signature().Recv() == nil {
		return ""
	}

	return c.localTypeName(fn.Signature().Recv().Type())
}

// localTypeName returns the name of typ, or of the type it points to, when
// it is a named type of the package, or "" otherwise.
func (c checker) localTypeName(typ types.Type) string {
	if ptr, ok := typ.(*types.Pointer); ok {
		typ = ptr.Elem()
	}

	named, ok := typ.(*types.Named)
	if !ok || named.Obj().Pkg() != c.pass.Pkg {
		return ""
	}

	return named.Obj().Name()
}

func run(pass *analysis.Pass) (any, error) {
	c := checker{
		pass:     pass,
		pkgName:  strings.TrimSuffix(pass.Pkg.Name(), "_test"),
		entities: entities(pass),
	}

	for _, file := range pass.Files {
		if ast.IsGenerated(file) {
			continue
		}

		c.checkFile(file)
	}

	return nil, nil //nolint:nilnil // the analyzer has no result
}

// constructorPrefix returns "New" or "new" when name is a constructor name:
// the prefix alone or followed by an upper-case letter.
func constructorPrefix(name string) (string, bool) {
	for _, prefix := range []string{"New", "new"} {
		rest, ok := strings.CutPrefix(name, prefix)
		if !ok {
			continue
		}

		r, _ := utf8.DecodeRuneInString(rest)
		if rest == "" || unicode.IsUpper(r) {
			return prefix, true
		}
	}

	return "", false
}

// entities returns the names of the entities declared in the package's
// files, test files excluded.
func entities(pass *analysis.Pass) map[string]bool {
	names := make(map[string]bool)

	for _, file := range pass.Files {
		if strings.HasSuffix(pass.Fset.Position(file.Pos()).Filename, "_test.go") {
			continue
		}

		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.TYPE {
				continue
			}

			for _, spec := range gen.Specs {
				if typeSpec, ok := spec.(*ast.TypeSpec); ok && isEntity(typeSpec) {
					names[typeSpec.Name.Name] = true
				}
			}
		}
	}

	return names
}

// isEntity reports whether spec is a struct with a field tagged with one of
// entityTags.
func isEntity(spec *ast.TypeSpec) bool {
	st, ok := spec.Type.(*ast.StructType)
	if !ok {
		return false
	}

	for _, field := range st.Fields.List {
		if field.Tag == nil {
			continue
		}

		tag, err := strconv.Unquote(field.Tag.Value)
		if err != nil {
			continue
		}

		for _, key := range entityTags {
			if _, ok := reflect.StructTag(tag).Lookup(key); ok {
				return true
			}
		}
	}

	return false
}

func upperFirst(s string) string {
	r, size := utf8.DecodeRuneInString(s)

	return string(unicode.ToUpper(r)) + s[size:]
}
