//go:build !release

package e2e

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// sizingCalls are the view options (and element constructors) that take
// pixels.
var sizingCalls = []string{
	"W", "H", "MinW", "MaxW", "MinH", "MaxH",
	"Pad", "PadX", "PadY", "PadL", "PadT", "PadR", "PadB",
	"Margin", "MarginX", "MarginY", "MarginL", "MarginT", "MarginR", "MarginB",
	"Gap", "BorderInset", "DismissMargin", "FloatTR", "FloatAt", "Separator", "VRuleInset",
}

// sizesFile is the one file that may spell pixels out.
const sizesFile = "internal/ui/sizes/sizes.go"

// sizeLiteralException is a sizing call that may hold a literal. It is keyed
// on the file and the call as go/printer writes it, not on a line, so an edit
// above the call does not move the row.
type sizeLiteralException struct {
	file, call, reason string
}

// sizeLiteralExceptions only shrinks: a new size belongs in internal/ui/sizes.
var sizeLiteralExceptions = []sizeLiteralException{
	{"internal/ui/overlays/calltrace/calltrace.go", "H(min(ctx.Sizes.DialogMaxH, height-2*ctx.Sizes.DialogMargin))", "not yet moved: the log's height is computed in the view"},
	{"internal/ui/editor/ws/view.go", "H(ctx.Sizes.Row + 2*looseGap)", "not yet moved: the composer bar's height is computed in the view"},
	{"internal/ui/editor/urlbar/view.go", "VRuleInset(8)", "not yet moved: the inset of the URL bar's dividers"},
}

// sizeLiterals returns the sizing calls of source that hold an integer
// literal above 1, anywhere in an argument: 2*gutter counts too, so a view
// does no size arithmetic of its own. 0 and 1 are "none" and "a hairline".
// Calls are matched by name, dot-imported or through the view package, so a
// size handed over in a variable or a table field is not seen.
func sizeLiterals(fileSet *token.FileSet, source *ast.File) []string {
	var found []string
	ast.Inspect(source, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok || !isSizingCall(call) || !slices.ContainsFunc(call.Args, holdsSizeLiteral) {
			return true
		}
		var text bytes.Buffer
		if err := printer.Fprint(&text, fileSet, call); err != nil {
			panic(err) // a node the parser just made always prints
		}
		found = append(found, text.String())
		return true
	})
	return found
}

func isSizingCall(call *ast.CallExpr) bool {
	switch function := call.Fun.(type) {
	case *ast.Ident:
		return slices.Contains(sizingCalls, function.Name)
	case *ast.SelectorExpr:
		qualifier, ok := function.X.(*ast.Ident)
		return ok && qualifier.Name == "view" && slices.Contains(sizingCalls, function.Sel.Name)
	}
	return false
}

func holdsSizeLiteral(argument ast.Expr) bool {
	holds := false
	ast.Inspect(argument, func(node ast.Node) bool {
		literal, ok := node.(*ast.BasicLit)
		if ok && literal.Kind == token.INT {
			value, err := strconv.ParseInt(literal.Value, 0, 64)
			holds = holds || err != nil || value > 1
		}
		return !holds
	})
	return holds
}

// uiSources parses every non-test Go file under internal/ui except sizesFile,
// keyed by module-relative path.
func uiSources(t *testing.T, fileSet *token.FileSet) map[string]*ast.File {
	t.Helper()
	sources := map[string]*ast.File{}
	err := filepath.WalkDir("../internal/ui", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		name := strings.TrimPrefix(filepath.ToSlash(path), "../")
		if name == sizesFile {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		sources[name], err = parser.ParseFile(fileSet, name, data, 0)
		return err
	})
	if err != nil {
		t.Fatalf("parse internal/ui: %v", err)
	}
	if len(sources) == 0 {
		t.Fatal("no source under internal/ui")
	}
	return sources
}

func TestSizeLiteralsAreFound(t *testing.T) {
	cases := []struct {
		name, code string
		want       []string
	}{
		{"dot-imported option", `Row(H(28))`, []string{"H(28)"}},
		{"qualified option", `view.Gap(6)`, []string{"view.Gap(6)"}},
		{"arithmetic holds a literal", `PadX(2 * gutter)`, []string{"PadX(2 * gutter)"}},
		{"one of two arguments", `FloatTR(top, 12)`, []string{"FloatTR(top, 12)"}},
		{"none and hairline", `Row(Gap(0), Pad(1))`, nil},
		{"a size by name", `H(ctx.Sizes.Row)`, nil},
		{"not a sizing call", `Grow(2)`, nil},
		{"a method of something else", `c.Gap(6)`, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fileSet := token.NewFileSet()
			source, err := parser.ParseFile(fileSet, "case.go", "package p\nvar _ = "+tc.code+"\n", 0)
			if err != nil {
				t.Fatal(err)
			}
			if got := sizeLiterals(fileSet, source); !slices.Equal(got, tc.want) {
				t.Errorf("sizeLiterals(%s) = %q, want %q", tc.code, got, tc.want)
			}
		})
	}
}

func TestViewsHoldNoSizeLiterals(t *testing.T) {
	fileSet := token.NewFileSet()
	sources := uiSources(t, fileSet)
	used := make([]bool, len(sizeLiteralExceptions))
	for name, source := range sources {
		for _, call := range sizeLiterals(fileSet, source) {
			row := slices.IndexFunc(sizeLiteralExceptions, func(exception sizeLiteralException) bool {
				return exception.file == name && exception.call == call
			})
			if row < 0 {
				t.Errorf("%s: %s holds a size literal: name the size in %s", name, call, sizesFile)
				continue
			}
			used[row] = true
		}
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
