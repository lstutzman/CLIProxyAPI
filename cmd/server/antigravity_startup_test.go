package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

// Check startup for both CLI launch modes and for SDK users without running
// an HTTP listener or any of the other providers' background jobs.
func TestStartupDoesNotScheduleAntigravityVersionFetch(t *testing.T) {
	for _, path := range []string{"main.go", "../../sdk/cliproxy/service_lifecycle.go"} {
		files := token.NewFileSet()
		source, err := parser.ParseFile(files, path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(source, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}
			if selector, ok := call.Fun.(*ast.SelectorExpr); ok && selector.Sel.Name == "StartAntigravityVersionUpdater" {
				t.Errorf("%s schedules an Antigravity version fetch", files.Position(call.Pos()))
			}
			return true
		})
	}
}
