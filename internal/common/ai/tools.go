// Package ai provides reusable AI infrastructure capabilities.
package ai

import (
	"encoding/json"

	"github.com/cloudwego/eino/schema"
)

// Spec 是工具的描述信息。
type Spec struct {
	Name        string
	Description string
	Params      *schema.ParamsOneOf
}

// Info 转换成 eino 所需的工具元信息；未声明参数时返回空参数对象。
func (s Spec) Info() *schema.ToolInfo {
	params := s.Params
	if params == nil {
		params = schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{})
	}
	return &schema.ToolInfo{Name: s.Name, Desc: s.Description, ParamsOneOf: params}
}

// Summarize 根据执行结果生成落库用的状态与摘要 JSON。
func Summarize(result any, runErr error, clip func(string, int) string) (string, json.RawMessage) {
	if runErr != nil {
		summary, _ := json.Marshal(map[string]any{"error": clip(runErr.Error(), 500)})
		return "failed", summary
	}
	summary, _ := json.Marshal(result)
	return "success", summary
}
