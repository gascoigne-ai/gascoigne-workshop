//go:build !release

package e2e

import (
	"bytes"
	"encoding/json"
	"go/ast"
	"go/constant"
	"go/importer"
	"go/parser"
	"go/printer"
	"go/token"
	"go/types"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// sizingCalls are the toolkit functions that take pixels, each with the
// indexes of its pixel arguments; nil means all of them.
var sizingCalls = map[string][]int{
	"W": nil, "H": nil, "MinW": nil, "MaxW": nil, "MinH": nil, "MaxH": nil,
	"Pad": nil, "PadX": nil, "PadY": nil, "PadL": nil, "PadT": nil, "PadR": nil, "PadB": nil,
	"Margin": nil, "MarginX": nil, "MarginY": nil, "MarginL": nil, "MarginT": nil, "MarginR": nil, "MarginB": nil,
	"Gap": nil, "BorderInset": nil, "DismissMargin": nil, "FloatTR": nil, "FloatAt": nil, "Separator": nil, "VRuleInset": nil,
	"MinFirst": nil, "MinSecond": nil, "FieldPad": nil,
	"Resizable":       {1, 2, 3, 4}, // the least and most width and height
	"ResizableDialog": {1, 2, 3, 4},
	"Toasts":          {1, 2, 3}, // the window's size and the inset at its bottom
	"OpenMenu":        {2, 3},    // the position, after the context
	"FormRow":         {1},       // the label column; the label and the items are not sizes
	"Split":           {1},       // the first pane's default size
}

// sizesFile is the one file that may spell pixels out; a constant of its
// package is a named size wherever it is used.
const (
	sizesFile    = "internal/ui/sizes/sizes.go"
	sizesPackage = "/internal/ui/sizes"
)

// sizeLiteralException is a finding that may stay. It is keyed on the file and
// the code as go/printer writes it, not on a line, so an edit above it does not
// move the row.
type sizeLiteralException struct {
	file, call, reason string
}

// sizeLiteralExceptions only shrinks: a new size belongs in internal/ui/sizes.
var sizeLiteralExceptions []sizeLiteralException

// sizeLiteral is a place where pixels are spelled out.
type sizeLiteral struct {
	position token.Position
	code     string
}

// sizeLiterals returns, for the files of one type-checked package, the sizing
// calls with a constant above 1 anywhere in a pixel argument (a literal, a
// named constant, arithmetic on either: a view does no size arithmetic of its
// own), and the places that set a variable or a struct field used as a size to
// such a constant. 0 and 1 are "none" and "a hairline". It does not follow a
// size through a function parameter, a slice or map element, or a field that
// another package declares.
func sizeLiterals(fileSet *token.FileSet, files []*ast.File, info *types.Info) []sizeLiteral {
	var found []sizeLiteral
	report := func(node ast.Node) {
		var text bytes.Buffer
		if err := printer.Fprint(&text, fileSet, node); err != nil {
			panic(err) // a node the parser just made always prints
		}
		found = append(found, sizeLiteral{fileSet.Position(node.Pos()), text.String()})
	}
	sizeVariables := map[types.Object]bool{}
	for _, file := range files {
		ast.Inspect(file, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}
			arguments := pixelArguments(info, call)
			for _, argument := range arguments {
				markSizeVariables(info, argument, sizeVariables)
			}
			if slices.ContainsFunc(arguments, func(argument ast.Expr) bool { return holdsSizeConstant(info, argument) }) {
				report(call)
			}
			return true
		})
	}
	isSize := func(target ast.Expr) bool {
		switch target := target.(type) {
		case *ast.Ident:
			return sizeVariables[info.ObjectOf(target)]
		case *ast.SelectorExpr:
			return sizeVariables[info.Uses[target.Sel]]
		}
		return false
	}
	for _, file := range files {
		ast.Inspect(file, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.AssignStmt:
				for i, value := range node.Rhs {
					if len(node.Lhs) == len(node.Rhs) && isSize(node.Lhs[i]) && holdsSizeConstant(info, value) {
						report(node)
					}
				}
			case *ast.ValueSpec:
				for i, value := range node.Values {
					if len(node.Names) == len(node.Values) && isSize(node.Names[i]) && holdsSizeConstant(info, value) {
						report(node)
					}
				}
			case *ast.CompositeLit:
				literalType := info.TypeOf(node)
				if literalType == nil {
					return true
				}
				if pointer, ok := literalType.Underlying().(*types.Pointer); ok {
					literalType = pointer.Elem() // an elided &T in a slice or map
				}
				structure, ok := literalType.Underlying().(*types.Struct)
				if !ok {
					return true
				}
				for i, element := range node.Elts {
					if pair, keyed := element.(*ast.KeyValueExpr); keyed {
						if isSize(pair.Key) && holdsSizeConstant(info, pair.Value) {
							report(pair)
						}
					} else if sizeVariables[structure.Field(i)] && holdsSizeConstant(info, element) {
						report(node)
					}
				}
			}
			return true
		})
	}
	return found
}

// markSizeVariables records the variables and fields whose value reaches
// expression as pixels: of a selector or an index only what it selects, not the
// struct or slice holding it.
func markSizeVariables(info *types.Info, expression ast.Expr, found map[types.Object]bool) {
	ast.Inspect(expression, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.SelectorExpr:
			if variable, ok := info.Uses[node.Sel].(*types.Var); ok {
				found[variable] = true
			}
			return false
		case *ast.IndexExpr:
			return false
		case *ast.Ident:
			if variable, ok := info.Uses[node].(*types.Var); ok {
				found[variable] = true
			}
		}
		return true
	})
}

// pixelArguments are the arguments of call that take pixels, when it calls a
// sizing function of the toolkit.
func pixelArguments(info *types.Info, call *ast.CallExpr) []ast.Expr {
	var name *ast.Ident
	switch function := call.Fun.(type) {
	case *ast.Ident:
		name = function
	case *ast.SelectorExpr:
		name = function.Sel
	default:
		return nil
	}
	function, ok := info.Uses[name].(*types.Func)
	if !ok || function.Pkg() == nil || !strings.HasPrefix(function.Pkg().Path(), toolkitModule+"/") {
		return nil
	}
	if function.Type().(*types.Signature).Recv() != nil {
		return nil
	}
	indexes, sizing := sizingCalls[function.Name()]
	if !sizing {
		return nil
	}
	if indexes == nil {
		return call.Args
	}
	var arguments []ast.Expr
	for _, i := range indexes {
		if i < len(call.Args) {
			arguments = append(arguments, call.Args[i])
		}
	}
	return arguments
}

// holdsSizeConstant tells whether expression holds a numeric constant above 1
// that is not one of the sizes package.
func holdsSizeConstant(info *types.Info, expression ast.Expr) bool {
	holds := false
	ast.Inspect(expression, func(node ast.Node) bool {
		part, ok := node.(ast.Expr)
		if !ok || holds {
			return !holds
		}
		var name *ast.Ident
		switch part := part.(type) {
		case *ast.Ident:
			name = part
		case *ast.SelectorExpr:
			name = part.Sel
		}
		if name != nil {
			if object, ok := info.Uses[name].(*types.Const); ok && object.Pkg() != nil && strings.HasSuffix(object.Pkg().Path(), sizesPackage) {
				return false
			}
		}
		value := info.Types[part].Value
		if value != nil && (value.Kind() == constant.Int || value.Kind() == constant.Float) {
			holds = constant.Compare(value, token.GTR, constant.MakeInt64(1))
		}
		return !holds
	})
	return holds
}

// uiPackage is the part of `go list -export -json` the size check reads.
type uiPackage struct {
	ImportPath, Dir, Export string
	GoFiles                 []string
}

// listUI lists the packages under internal/ui and all they depend on, each with
// the file of its compiled export data.
func listUI(t *testing.T, tags string) []uiPackage {
	t.Helper()
	args := []string{"list", "-export", "-deps"}
	if tags != "" {
		args = append(args, "-tags", tags)
	}
	args = append(args, "-json=ImportPath,Dir,Export,GoFiles", "./internal/ui/...")
	decoder := json.NewDecoder(bytes.NewReader(goList(t, args...)))
	var packages []uiPackage
	for {
		var pkg uiPackage
		err := decoder.Decode(&pkg)
		if err == io.EOF {
			return packages
		}
		if err != nil {
			t.Fatalf("decode go list output: %v", err)
		}
		packages = append(packages, pkg)
	}
}

// exportImporter imports the listed packages from their export data.
func exportImporter(fileSet *token.FileSet, packages []uiPackage) types.Importer {
	exports := map[string]string{}
	for _, pkg := range packages {
		exports[pkg.ImportPath] = pkg.Export
	}
	return importer.ForCompiler(fileSet, "gc", func(path string) (io.ReadCloser, error) {
		return os.Open(exports[path])
	})
}

// typeCheck resolves the names and constants of one package's files.
func typeCheck(t *testing.T, fileSet *token.FileSet, imports types.Importer, path string, files []*ast.File) *types.Info {
	t.Helper()
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{},
		Defs:  map[*ast.Ident]types.Object{},
		Uses:  map[*ast.Ident]types.Object{},
	}
	config := types.Config{Importer: imports}
	if _, err := config.Check(path, fileSet, files, info); err != nil {
		t.Fatalf("type-check %s: %v", path, err)
	}
	return info
}

func TestSizeLiteralsAreFound(t *testing.T) {
	const header = `package p
import (
	"github.com/gascoigne-ai/uitoolkit/core"
	. "github.com/gascoigne-ai/uitoolkit/view"
	"github.com/gascoigne-ai/uitoolkit/widget"
)
var (
	ctx *core.Ctx
	gutter, top int
	_ = Row
	_ = widget.Button
)
`
	cases := []struct {
		name, code string
		want       []string
	}{
		{"dot-imported option", `var _ = Row(H(28))`, []string{"H(28)"}},
		{"qualified option", `var _ = widget.Button("", Gap(6))`, []string{"Gap(6)"}},
		{"a form row's label column", `var _ = widget.FormRow("Timeout", 160)`, []string{`widget.FormRow("Timeout", 160)`}},
		{"a form row's items are not its column", `var _ = widget.FormRow("Timeout", 0, Text("404"))`, nil},
		{"arithmetic holds a literal", `var _ = PadX(2 * gutter)`, []string{"PadX(2 * gutter)"}},
		{"one of two arguments", `var _ = FloatTR(top, 12)`, []string{"FloatTR(top, 12)"}},
		{"none and hairline", `var _ = Row(Gap(0), Pad(1))`, nil},
		{"a size by name", `var _ = H(ctx.Sizes.Row)`, nil},
		{"not a sizing call", `var _ = Grow(2)`, nil},
		{"a method of something else", `type c struct{}; func (c) Gap(int) int { return 0 }; var _ = c{}.Gap(6)`, nil},
		{"a function of the same name", `func Gap(int) int { return 0 }; var _ = Gap(6)`, nil},
		{"a named constant", `var _ = W(w); const w = 40`, []string{"W(w)"}},
		{"a split pane's least size", `var _ = widget.MinFirst(160)`, []string{"widget.MinFirst(160)"}},
		{"a split's default", `var _ = widget.Split(nil, 300)`, []string{"widget.Split(nil, 300)"}},
		{"a resizable dialog's limits", `var _ = widget.ResizableDialog(nil, 520, 0, 0, 0)`, []string{"widget.ResizableDialog(nil, 520, 0, 0, 0)"}},
		{"a resizable's limits", `var _ = widget.Resizable(nil, 0, 0, 0, 360)`, []string{"widget.Resizable(nil, 0, 0, 0, 360)"}},
		{"a field's padding", `var _ = widget.FieldPad(8)`, []string{"widget.FieldPad(8)"}},
		{"a toast area", `var _ = widget.Toasts(nil, 0, 0, 40)`, []string{"widget.Toasts(nil, 0, 0, 40)"}},
		{"a menu's position", `func f() { widget.OpenMenu(ctx, 0, 300, nil) }`, []string{"widget.OpenMenu(ctx, 0, 300, nil)"}},
		{"a keyed table field", `type row struct{ width int }; var rows = []row{{width: 40}}; func f() { W(rows[0].width) }`, []string{"width: 40"}},
		{"a positional table field", `type row struct{ width int }; var rows = []*row{{40}}; func f() { W(rows[0].width) }`, []string{"{40}"}},
		{"a field no call takes", `type row struct{ count int }; var _ = row{count: 40}`, nil},
		{"a variable", `func f() { width := 40; W(width) }`, []string{"width := 40"}},
	}
	listed := listUI(t, "")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fileSet := token.NewFileSet()
			code := header
			if strings.HasPrefix(tc.name, "a function of") {
				code = "package p\n" // no dot import to clash with
			}
			file, err := parser.ParseFile(fileSet, "case.go", code+tc.code+"\n", 0)
			if err != nil {
				t.Fatal(err)
			}
			info := typeCheck(t, fileSet, exportImporter(fileSet, listed), "p", []*ast.File{file})
			var got []string
			for _, literal := range sizeLiterals(fileSet, []*ast.File{file}, info) {
				got = append(got, literal.code)
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("sizeLiterals(%s) = %q, want %q", tc.code, got, tc.want)
			}
		})
	}
}

func TestViewsHoldNoSizeLiterals(t *testing.T) {
	module := moduleName(t)
	used := make([]bool, len(sizeLiteralExceptions))
	reported := map[string]bool{} // most files are in both tag sets
	checked := 0
	for _, tags := range layerTagSets {
		fileSet := token.NewFileSet()
		listed := listUI(t, tags)
		imports := exportImporter(fileSet, listed)
		for _, pkg := range listed {
			dir := relativeTo(module, pkg.ImportPath)
			if !strings.HasPrefix(dir, "internal/ui/") || len(pkg.GoFiles) == 0 {
				continue
			}
			var files []*ast.File
			for _, name := range pkg.GoFiles {
				file, err := parser.ParseFile(fileSet, filepath.Join(pkg.Dir, name), nil, 0)
				if err != nil {
					t.Fatal(err)
				}
				files = append(files, file)
			}
			checked++
			info := typeCheck(t, fileSet, imports, pkg.ImportPath, files)
			for _, literal := range sizeLiterals(fileSet, files, info) {
				name := dir + "/" + filepath.Base(literal.position.Filename)
				where := name + ":" + literal.code
				if name == sizesFile || reported[where] {
					continue
				}
				row := slices.IndexFunc(sizeLiteralExceptions, func(exception sizeLiteralException) bool {
					return exception.file == name && exception.call == literal.code
				})
				if row >= 0 {
					used[row] = true
					continue
				}
				reported[where] = true
				t.Errorf("%s:%d: %s holds a size literal: name the size in %s", name, literal.position.Line, literal.code, sizesFile)
			}
		}
	}
	if checked == 0 {
		t.Fatal("no package under internal/ui")
	}
	for i, exception := range sizeLiteralExceptions {
		if exception.reason == "" {
			t.Errorf("exception %s %s needs a reason", exception.file, exception.call)
		}
		if !used[i] {
			t.Errorf("exception %s %s matches no call: drop it", exception.file, exception.call)
		}
	}
}
