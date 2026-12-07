package factory

import (
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"strconv"
	"testing"

	"github.com/term-llm/term-llm/internal/cliwire"
	"github.com/term-llm/term-llm/internal/llm/providers/agyacp"
)

func TestSafeBoundaryEnvironmentNamesMatchLegacy(t *testing.T) {
	// The legacy constant is intentionally private. Parse it instead of changing
	// that implementation just to expose a test-only accessor.
	file, err := parser.ParseFile(token.NewFileSet(), "../providers/clibin/cli_proxy.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	root := ""
	ast.Inspect(file, func(node ast.Node) bool {
		spec, ok := node.(*ast.ValueSpec)
		if !ok {
			return true
		}
		for i, name := range spec.Names {
			if name.Name == "agyProxyRootEnv" {
				literal, ok := spec.Values[i].(*ast.BasicLit)
				if ok {
					root, _ = strconv.Unquote(literal.Value)
				}
			}
		}
		return true
	})
	if root == "" {
		t.Fatal("legacy root constant not found")
	}
	names := agyacp.RefusedRouteEnvironmentNames()
	if !slices.Contains(names, root) || !slices.Contains(names, cliwire.TraceRootEnv) {
		t.Fatalf("boundary names=%v legacy=%s wire=%s", names, root, cliwire.TraceRootEnv)
	}
}
