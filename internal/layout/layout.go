// Package layout checks the parts of the file layout that golangci-lint's
// decorder, grouper and funcorder leave out: unexported types before exported
// ones in the type block, entities in entity.go, constructor names, and
// constructors, then methods, then functions, each exported before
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

Inside a type (...) block, unexported types come before exported ones.
An entity, a struct with a field tagged db or gorm, is declared in a file
named entity.go, and entity.go declares no other type; test files are
exempt.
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
			k := c.kindOf(decl)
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
	var exported string

	for _, spec := range decl.Specs {
		typeSpec, ok := spec.(*ast.TypeSpec)
		if !ok {
			continue
		}

		name := typeSpec.Name
		switch {
		case name.IsExported() && exported == "":
			exported = name.Name
		case !name.IsExported() && exported != "":
			c.pass.Reportf(name.Pos(), "unexported type %s should be declared before exported type %s",
				name.Name, exported)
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

func (c checker) kindOf(decl *ast.FuncDecl) kind {
	exported := decl.Name.IsExported()

	switch {
	case decl.Recv != nil && exported:
		return exportedMethod
	case decl.Recv != nil:
		return unexportedMethod
	case c.checkConstructor(decl):
		return constructor
	case exported:
		return exportedFunction
	default:
		return unexportedFunction
	}
}

// checkConstructor reports whether decl is a constructor and, if it is,
// whether its name follows the convention.
func (c checker) checkConstructor(decl *ast.FuncDecl) bool {
	name := decl.Name.Name
	prefix, ok := constructorPrefix(name)
	if !ok {
		return false
	}

	typ := c.constructedType(decl)
	if typ == "" {
		return false
	}

	stutter := prefix + upperFirst(typ)
	if strings.EqualFold(typ, c.pkgName) {
		if suffix, ok := strings.CutPrefix(name, stutter); ok {
			c.pass.Reportf(decl.Name.Pos(),
				"constructor %s of %s should be named %s%s: the type has the package's name",
				name, typ, prefix, suffix)
		}

		return true
	}

	if !strings.HasPrefix(name, stutter) {
		c.pass.Reportf(decl.Name.Pos(), "constructor %s of %s should be named %s%s",
			name, typ, stutter, strings.TrimPrefix(name, prefix))
	}

	return true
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

	typ := results.At(0).Type()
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
		pass:    pass,
		pkgName: strings.TrimSuffix(pass.Pkg.Name(), "_test"),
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
