// Package ai provides reusable AI infrastructure capabilities.
package ai

import (
	"errors"
	"strings"
	"text/template"
)

// Render 渲染提示词模板，缺失变量直接报错，并限制渲染结果不超过 40 KB。
func Render(content string, values map[string]string) (string, error) {
	tmpl, err := template.New("customer-support").Option("missingkey=error").Parse(content)
	if err != nil {
		return "", err
	}
	var output strings.Builder
	if err := tmpl.Execute(&output, values); err != nil {
		return "", err
	}
	if output.Len() > 40000 {
		return "", errors.New("rendered prompt exceeds 40 KB")
	}
	return output.String(), nil
}

// ClipError 截断错误消息，避免把 provider 返回的原始错误完整暴露给调用方。
func ClipError(value string, max int) string {
	value = strings.TrimSpace(value)
	if len(value) > max {
		value = value[:max]
	}
	return value
}
