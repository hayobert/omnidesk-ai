package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"reflect"
	"testing"
)

// TestHandlersRegisteredInRouter 保证 handlers 中每个 handler 都在某个路由注册文件中被引用。
// 新增 handler 只登记装配却忘记注册路由时，这里会失败。
func TestHandlersRegisteredInRouter(t *testing.T) {
	files, err := filepath.Glob("routes*.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("find route files: %v", err)
	}

	referenced := make(map[string]bool)
	for _, name := range files {
		file, err := parser.ParseFile(token.NewFileSet(), name, nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", name, err)
		}
		ast.Inspect(file, func(node ast.Node) bool {
			sel, ok := node.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			// newRouter uses a.Handler; the per-module helpers use d.a.Handler.
			if root, ok := sel.X.(*ast.Ident); ok && root.Name == "a" {
				referenced[sel.Sel.Name] = true
			}
			if nested, ok := sel.X.(*ast.SelectorExpr); ok {
				if owner, ok := nested.X.(*ast.Ident); ok && owner.Name == "d" && nested.Sel.Name == "a" {
					referenced[sel.Sel.Name] = true
				}
			}
			return true
		})
	}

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
