package contract

import (
	"go/parser"
	"go/token"
	"path/filepath"
	"testing"
)

// TestContractDoesNotImportModel 锁定 contract → model 的依赖方向：
// HTTP 契约层只能定义自己的值类型，持久层模型需通过 model 包的转换函数适配。
func TestContractDoesNotImportModel(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("find contract files: %v", err)
	}
	for _, name := range files {
		file, err := parser.ParseFile(token.NewFileSet(), name, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatalf("parse %s: %v", name, err)
		}
		for _, spec := range file.Imports {
			path := spec.Path.Value
			if path == `"github.com/hayobert/omnidesk-ai/internal/model"` {
				t.Fatalf("%s imports internal/model", name)
			}
		}
	}
}
