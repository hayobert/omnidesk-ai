package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"reflect"
	"testing"
)

// TestHandlersRegisteredInRouter 保证 handlers 中每个 handler 都在 newRouter 中被直接引用。
// 新增 handler 只登记装配却忘记注册路由时，这里会失败。
func TestHandlersRegisteredInRouter(t *testing.T) {
	file, err := parser.ParseFile(token.NewFileSet(), "routes.go", nil, 0)
	if err != nil {
		t.Fatalf("parse routes.go: %v", err)
	}

	referenced := make(map[string]bool)
	ast.Inspect(file, func(node ast.Node) bool {
		sel, ok := node.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		root, ok := sel.X.(*ast.Ident)
		if ok && root.Name == "a" {
			referenced[sel.Sel.Name] = true
		}
		return true
	})

	svc, err := parser.ParseFile(token.NewFileSet(), "app.go", nil, 0)
	if err != nil {
		t.Fatalf("parse app.go: %v", err)
	}
	constructed := make(map[string]bool)
	ast.Inspect(svc, func(node ast.Node) bool {
		lit, ok := node.(*ast.CompositeLit)
		if !ok {
			return true
		}
		ident, ok := lit.Type.(*ast.Ident)
		if !ok || ident.Name != "Handlers" {
			return true
		}
		for _, elt := range lit.Elts {
			if kv, ok := elt.(*ast.KeyValueExpr); ok {
				if key, ok := kv.Key.(*ast.Ident); ok {
					constructed[key.Name] = true
				}
			}
		}
		return true
	})

	typ := reflect.TypeOf(Handlers{})
	for i := 0; i < typ.NumField(); i++ {
		name := typ.Field(i).Name
		if !constructed[name] {
			t.Errorf("handler %s is not constructed in newHandlers", name)
		}
		if !referenced[name] {
			t.Errorf("handler %s is wired in newHandlers but never used in newRouter", name)
		}
	}
}
