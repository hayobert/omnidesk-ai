// Command genmodels 基于现有 model 包的结构定义生成类型安全的 query 层。
//
// 设计说明：持久化模型仍由 internal/model 中的结构定义（其类型、可空性、
// 自定义类型 Vector/StringArray 已被业务代码广泛使用）。本工具用 gorm.io/gen
// 读取这些结构，生成类型安全的 query/DAO，而不是从库反向生成模型结构——
// 后者会把 uuid.UUID 退化为 string、把单数表名生成复数类型，破坏现有引用。
//
// 用法：go run ./scripts/genmodels
// 可选环境变量 GEN_OUT_DIR 指定输出目录（默认 internal/model/query）。
package main

import (
	"fmt"
	"os"

	"github.com/hayobert/omnidesk-ai/internal/model"
	"gorm.io/gen"
)

func main() {
	outDir := os.Getenv("GEN_OUT_DIR")
	if outDir == "" {
		outDir = "internal/model/query"
	}

	g := gen.NewGenerator(gen.Config{
		OutPath: outDir,
		Mode:    gen.WithDefaultQuery | gen.WithQueryInterface,
		// 指向现有 model 包，query 引用 model.CustomerModel 等既有类型。
		ModelPkgPath: "github.com/hayobert/omnidesk-ai/internal/model",
	})

	// 基于现有模型结构生成 query，保证字段名/类型与业务代码完全一致。
	models := model.AllModels()
	args := make([]interface{}, len(models))
	for i, m := range models {
		args[i] = m.Model
	}
	g.ApplyBasic(args...)
	g.Execute()

	fmt.Printf("generated query layer for %d models into %s\n", len(models), outDir)
}
