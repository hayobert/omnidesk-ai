package handler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"testing"
)

// TestHandlersDoNotOpenTransactions 锁定事务所有权：
// handler 只解析请求/封装响应，事务的开启、提交和回滚由 logic 层负责。
func TestHandlersDoNotOpenTransactions(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("find handler files: %v", err)
	}
	for _, name := range files {
		file, err := parser.ParseFile(token.NewFileSet(), name, nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", name, err)
		}
		ast.Inspect(file, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			switch sel.Sel.Name {
			case "Begin", "Commit", "Rollback":
				t.Errorf("%s calls .%s() in handler layer", name, sel.Sel.Name)
			}
			return true
		})
	}
}
