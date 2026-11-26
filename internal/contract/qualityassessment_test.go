package contract

import (
	"encoding/json"
	"testing"
)

// TestQualityAssessmentJSONFields 锁定 AI 质检 JSON 线格式与结构体字段的映射，
// 尤其是 overall_score：缺少 json tag 时会解析为 0，导致质检得分永远显示 0 分。
func TestQualityAssessmentJSONFields(t *testing.T) {
	raw := `{
		"overall_score":78,
		"summary":"整体表现良好",
		"strengths":["响应及时"],
		"improvements":["礼貌用语可加强"],
		"flags":[{"category":"沟通表达","severity":"medium","evidence":"有什么问题吗","recommendation":"增加问候语"}],
		"criteria":[{"name":"礼貌","score":60,"feedback":"开场白缺少问候"}]
	}`
	var got QualityAssessment
	if err := json.Unmarshal([]byte(raw), &got); err != nil {
		t.Fatalf("unmarshal quality assessment: %v", err)
	}
	if got.OverallScore != 78 {
		t.Fatalf("overall_score = %d, want 78", got.OverallScore)
	}
	if got.Summary != "整体表现良好" {
		t.Fatalf("summary = %q, want 整体表现良好", got.Summary)
	}
	if len(got.Criteria) != 1 || got.Criteria[0].Name != "礼貌" || got.Criteria[0].Score != 60 || got.Criteria[0].Feedback != "开场白缺少问候" {
		t.Fatalf("criteria = %+v", got.Criteria)
	}
	if len(got.Flags) != 1 || got.Flags[0].Category != "沟通表达" || got.Flags[0].Severity != "medium" || got.Flags[0].Recommendation != "增加问候语" {
		t.Fatalf("flags = %+v", got.Flags)
	}
	if len(got.Strengths) != 1 || got.Strengths[0] != "响应及时" || len(got.Improvements) != 1 || got.Improvements[0] != "礼貌用语可加强" {
		t.Fatalf("strengths=%v improvements=%v", got.Strengths, got.Improvements)
	}
}
