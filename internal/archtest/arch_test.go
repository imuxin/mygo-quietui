// Package archtest checks production package boundaries against the active Go build.
package archtest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/constant"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/imuxin/mygo-quietui/token/preset"
)

type goPackage struct {
	ImportPath, Dir, Export string
	Standard                bool
	Imports, Deps           []string
	CompiledGoFiles         []string
	Module                  *struct{ Path, Dir string }
}

// Package paths in this table are relative to the module reported by go list.
// The gallery is the composition root and can enumerate the presets directly.
type layer int

const (
	unregistered layer = iota
	model
	presets
	bridge
	primitive
	atoms
	domain
	suite
	gallery
	tool
	guard
)

func packageLayer(path string) (layer, string) {
	root, rest, _ := strings.Cut(path, "/")
	sub, _, _ := strings.Cut(rest, "/")
	switch root {
	case "token":
		if sub == "preset" {
			return presets, "token/preset"
		}
		return model, root
	case "theme":
		return bridge, root
	case "icon", "motion":
		return primitive, root
	case "ui":
		return atoms, root
	case "folder", "document", "database", "board":
		return domain, root
	case "workspace", "engine":
		return suite, root
	case "examples":
		if sub == "gallery" {
			return gallery, "examples/gallery"
		}
	case "cmd":
		if sub != "" {
			return tool, "cmd/" + sub
		}
	case "internal":
		if sub == "archtest" {
			return guard, "internal/archtest"
		}
	}
	return unregistered, path
}

func allowedImport(from, to string) bool {
	source, a := packageLayer(from)
	target, b := packageLayer(to)
	if source == unregistered || target == unregistered || target == guard {
		return false
	}
	if a == b {
		return true
	}
	switch source {
	case presets:
		return target == model
	case bridge, tool:
		return target == model || target == presets
	case primitive, atoms, domain, suite:
		return target < source && target != presets
	case gallery:
		return target < gallery
	}
	return false
}

func TestArchitecture(t *testing.T) {
	module, pkgs := loadPackages(t, "./...")
	prefix := module + "/"
	var layer2 []goPackage
	for _, path := range slices.Sorted(maps.Keys(pkgs)) {
		pkg := pkgs[path]
		if pkg.Module == nil || pkg.Module.Path != module {
			continue
		}
		rel := strings.TrimPrefix(path, prefix)
		l, _ := packageLayer(rel)
		if l == unregistered {
			t.Errorf("register package %s in the layer table", path)
			continue
		}
		if l == primitive || l == atoms || l == domain {
			layer2 = append(layer2, pkg)
		}
		pure := l == model || l == presets || l == tool
		for _, dep := range pkg.Imports {
			if target, local := strings.CutPrefix(dep, prefix); local && !allowedImport(rel, target) {
				t.Errorf("%s must not import %s", path, dep)
			}
			if pure && dep == "C" {
				t.Errorf("%s imports C; the offline toolchain requires pure Go", path)
			}
		}
		if pure {
			for _, dep := range pkg.Deps {
				p := pkgs[dep]
				if !p.Standard && (p.Module == nil || p.Module.Path != module) {
					t.Errorf("%s reaches non-standard dependency %s", path, dep)
				}
			}
		}
	}
	fset := token.NewFileSet()
	imports := exportImporter(fset, pkgs)
	style := loadStyleFields(t, imports, module)
	for _, pkg := range layer2 {
		t.Run(strings.TrimPrefix(pkg.ImportPath, prefix), func(t *testing.T) {
			var files []*ast.File
			for _, path := range pkg.CompiledGoFiles {
				if !filepath.IsAbs(path) {
					path = filepath.Join(pkg.Dir, path)
				}
				file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
				if err != nil {
					t.Fatal(err)
				}
				files = append(files, file)
			}
			for _, use := range style.check(t, fset, imports, pkg.ImportPath, files) {
				t.Errorf("%s: Layer 2 uses a theme identity or style condition (%s). Use semantic tokens.", use.at, use.expr)
			}
		})
	}
}

const nativeUI = "github.com/egoist/mygo/ui"

func TestStyleConditions(t *testing.T) {
	module, pkgs := loadPackages(t, "./token", nativeUI)
	fset := token.NewFileSet()
	imports := exportImporter(fset, pkgs)
	style := loadStyleFields(t, imports, module)
	t.Run("selector resolution", func(t *testing.T) {
		const source = `package sample
import (
	"strings"
	tok %q
	mygo %q
)
const presetID = %q
type Alias = tok.Theme
type Embedded struct { *Alias }
type Record struct { ID, Name, Group, Mode string }
func view(x Embedded, r Record, c *mygo.Context, mode tok.Mode, dark bool) {
	_, _, _, _ = r.ID, r.Name, r.Group, r.Mode
	_ = x.ID
	_ = x.Name
	_ = x.Group
	_ = x.Mode
	_ = x.Style
	if x.Style == tok.Classic {}
	if dark {}
	if r.Group == presetID {}
	if dark && tok.Dark == x.Mode {}
	if !c.Theme().Dark {}
	switch mode { case tok.Dark: }
	if strings.Compare(r.ID, presetID) == 0 {}
	if func() bool { return strings.EqualFold(r.Name, presetID) }() {}
}`
		// The fixture follows additions and renames in the preset registry.
		file, err := parser.ParseFile(fset, "style.go", fmt.Sprintf(source, module+"/token", nativeUI, preset.All()[0].ID), parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, use := range style.check(t, fset, imports, module+"/sample", []*ast.File{file}) {
			got = append(got, use.expr)
		}
		want := []string{"x.ID", "x.Name", "x.Group", "x.Mode", "x.Style", "x.Style", "dark", "presetID", "x.Mode", "c.Theme().Dark", "mode", "tok.Dark", "presetID", "presetID"}
		if !slices.Equal(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	})
	t.Run("interaction conditions", func(t *testing.T) {
		const source = `package sample
import mygo %q
const label = %q
func view(c *mygo.Context, row struct{ ID, Name, Group, Mode string; Dark bool }, hovered bool) {
	if hovered || row.Dark || row.ID == row.Name {}
	if mygo.Box().Key(label).FocusVisible() && row.Group != row.Mode {}
	for mygo.ButtonBase().Label(label).Focused() { break }
	switch { case mygo.Box().Key(label).FocusVisible(): }
	if func() bool { _ = label; return hovered }() {}
}`
		file, err := parser.ParseFile(fset, "interaction.go", fmt.Sprintf(source, nativeUI, preset.All()[0].ID), parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		if found := style.check(t, fset, imports, module+"/sample", []*ast.File{file}); len(found) != 0 {
			t.Errorf("interaction conditions reported at %v", found)
		}
	})
}

func exportImporter(fset *token.FileSet, pkgs map[string]goPackage) types.Importer {
	return importer.ForCompiler(fset, "gc", func(path string) (io.ReadCloser, error) {
		return os.Open(pkgs[path].Export)
	})
}

func loadPackages(t *testing.T, patterns ...string) (string, map[string]goPackage) {
	t.Helper()
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	args := []string{"list", "-mod=readonly", "-deps", "-compiled", "-export", "-json=ImportPath,Dir,Standard,Imports,Deps,CompiledGoFiles,Export,Module"}
	cmd := exec.Command("go", append(args, patterns...)...)
	cmd.Dir = root
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list: %v\n%s", err, &stderr)
	}
	pkgs := make(map[string]goPackage)
	module := ""
	decoder := json.NewDecoder(bytes.NewReader(out))
	for {
		var pkg goPackage
		err := decoder.Decode(&pkg)
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		pkgs[pkg.ImportPath] = pkg
		if pkg.Module != nil && pkg.Module.Dir == root {
			module = pkg.Module.Path
		}
	}
	if module == "" {
		t.Fatalf("go list did not report a module rooted at %s", root)
	}
	return module, pkgs
}

type styleFields struct {
	fields           map[types.Object]bool
	mode, style      types.Type
	element, context types.Type
	names            map[string]bool
}

func loadStyleFields(t *testing.T, imports types.Importer, module string) styleFields {
	t.Helper()
	s := styleFields{fields: make(map[types.Object]bool), names: make(map[string]bool)}
	for path, keys := range map[string][]string{
		module + "/token": {"ID", "Name", "Group", "Mode", "Style"},
		nativeUI:          {"Dark"},
	} {
		pkg, err := imports.Import(path)
		if err != nil {
			t.Fatal(err)
		}
		if path == module+"/token" {
			s.mode = pkg.Scope().Lookup("Mode").Type()
			s.style = pkg.Scope().Lookup("Style").Type()
		} else {
			s.element = pkg.Scope().Lookup("Element").Type()
			s.context = types.NewPointer(pkg.Scope().Lookup("Context").Type())
		}
		theme := pkg.Scope().Lookup("Theme").Type()
		for _, key := range keys {
			field, _, _ := types.LookupFieldOrMethod(theme, true, pkg, key)
			if field == nil {
				t.Fatalf("%s.Theme has no field %s", path, key)
			}
			s.fields[field] = true
		}
	}
	for _, th := range preset.All() {
		for _, name := range []string{th.ID, th.Name, th.Group, string(th.Mode), string(th.Style)} {
			if name != "" {
				s.names[strings.ToLower(name)] = true
			}
		}
	}
	return s
}

type styleUse struct {
	at   token.Position
	expr string
}

func (s styleFields) isIdentityField(expr *ast.SelectorExpr, info *types.Info) bool {
	sel := info.Selections[expr]
	return sel != nil && s.fields[sel.Obj()]
}

func (s styleFields) check(t *testing.T, fset *token.FileSet, imports types.Importer, path string, files []*ast.File) []styleUse {
	t.Helper()
	info := types.Info{Types: make(map[ast.Expr]types.TypeAndValue), Selections: make(map[*ast.SelectorExpr]*types.Selection)}
	config := types.Config{Importer: imports, Sizes: types.SizesFor("gc", runtime.GOARCH)}
	if _, err := config.Check(path, fset, files, &info); err != nil {
		t.Fatal(err)
	}
	var found []styleUse
	report := func(e ast.Expr) {
		found = append(found, styleUse{fset.Position(e.Pos()), types.ExprString(e)})
	}
	checkCondition := func(e ast.Expr) {
		if use := s.implicitCondition(e, &info); use != nil {
			report(use)
		}
	}
	for _, file := range files {
		ast.Inspect(file, func(node ast.Node) bool {
			switch n := node.(type) {
			case *ast.SelectorExpr:
				if s.isIdentityField(n, &info) {
					report(n)
				}
			case *ast.IfStmt:
				checkCondition(n.Cond)
			case *ast.ForStmt:
				checkCondition(n.Cond)
			case *ast.SwitchStmt:
				checkCondition(n.Tag)
			case *ast.CaseClause:
				for _, e := range n.List {
					checkCondition(e)
				}
			}
			return true
		})
	}
	return found
}

func (s styleFields) implicitCondition(expr ast.Expr, info *types.Info) ast.Expr {
	if expr == nil {
		return nil
	}
	var match ast.Expr
	var explicit bool
	ast.PreorderStack(expr, nil, func(node ast.Node, parents []ast.Node) bool {
		switch n := node.(type) {
		case *ast.FuncType:
			return false
		case *ast.BlockStmt, *ast.ReturnStmt:
			return true // A function literal can return the value being tested.
		case ast.Stmt:
			return false // The file walk checks nested statements independently.
		case *ast.SelectorExpr:
			if s.isIdentityField(n, info) {
				explicit = true // The file walk reports this field at its own position.
			}
		}
		if explicit || match != nil {
			return !explicit
		}
		e, ok := node.(ast.Expr)
		if ok && s.isStyleValue(e, parents, info) {
			match = e
		}
		return true
	})
	if explicit {
		return nil
	}
	return match
}

func (s styleFields) isStyleValue(e ast.Expr, parents []ast.Node, info *types.Info) bool {
	v := info.Types[e]
	if v.Type == nil {
		return false
	}
	if types.Identical(v.Type, s.mode) || types.Identical(v.Type, s.style) {
		return true
	}
	if v.Value != nil && v.Value.Kind() == constant.String {
		return s.names[strings.ToLower(constant.StringVal(v.Value))] && s.testedString(parents, info)
	}
	if id, ok := e.(*ast.Ident); ok && types.Identical(v.Type.Underlying(), types.Typ[types.Bool]) {
		switch strings.ToLower(id.Name) {
		case "dark", "light", "isdark", "islight", "darkmode", "lightmode", "isdarkmode", "islightmode":
			return true
		}
	}
	return false
}

// A registered string can also be a widget key or label. Follow its use up to
// the decision, stopping if it configures a native widget or context first.
func (s styleFields) testedString(parents []ast.Node, info *types.Info) bool {
	for _, parent := range slices.Backward(parents) {
		switch p := parent.(type) {
		case *ast.BinaryExpr:
			switch p.Op {
			case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ:
				return true
			}
		case *ast.CallExpr:
			result := info.TypeOf(p)
			if types.Identical(result, s.element) || types.Identical(result, s.context) {
				return false
			}
			if types.Identical(result.Underlying(), types.Typ[types.Bool]) {
				return true
			}
		}
	}
	return true
}

func TestImportDirections(t *testing.T) {
	for _, edge := range [][2]string{{"ui", "folder"}, {"folder", "board"}, {"motion", "workspace"}, {"database", "token/preset"}, {"workspace", "examples/gallery"}, {"cmd/export", "theme"}, {"token", "extra"}} {
		if allowedImport(edge[0], edge[1]) {
			t.Errorf("permitted forbidden import %s -> %s", edge[0], edge[1])
		}
	}
	for _, edge := range [][2]string{{"ui", "icon"}, {"board", "ui"}, {"document", "theme"}, {"workspace", "database"}, {"theme", "token/preset"}, {"examples/gallery", "token/preset"}, {"cmd/export", "token"}} {
		if !allowedImport(edge[0], edge[1]) {
			t.Errorf("rejected allowed import %s -> %s", edge[0], edge[1])
		}
	}
}
