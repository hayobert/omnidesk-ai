package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// AnalyticsSavedReportModel 对应 analytics_saved_reports 表的持久化模型。
type AnalyticsSavedReportModel struct {
	ID         uuid.UUID       `gorm:"column:id;type:uuid;primaryKey" json:"id"`
	TenantID   uuid.UUID       `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	Name       string          `gorm:"column:name;type:varchar(120);not null" json:"name"`
	ReportType string          `gorm:"column:report_type;type:varchar(32);not null" json:"report_type"`
	Config     json.RawMessage `gorm:"column:config;type:jsonb;not null" json:"config"`
	CreatedBy  uuid.UUID       `gorm:"column:created_by;type:uuid;not null" json:"created_by"`
	CreatedAt  time.Time       `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt  time.Time       `gorm:"column:updated_at;not null" json:"updated_at"`
}

func (AnalyticsSavedReportModel) TableName() string { return "analytics_saved_reports" }

// AnalyticsSavedReportModelColumns 定义 AnalyticsSavedReportModel 的列名，避免手写字符串。
var AnalyticsSavedReportModelCol = struct {
	ID         string
	TenantID   string
	Name       string
	ReportType string
	Config     string
	CreatedBy  string
	CreatedAt  string
	UpdatedAt  string
}{
	ID:         "id",
	TenantID:   "tenant_id",
	Name:       "name",
	ReportType: "report_type",
	Config:     "config",
	CreatedBy:  "created_by",
	CreatedAt:  "created_at",
	UpdatedAt:  "updated_at",
}

// NewAnalyticsSavedReportModel 构造 AnalyticsSavedReportModel 的零值实例。
func NewAnalyticsSavedReportModel() *AnalyticsSavedReportModel { return &AnalyticsSavedReportModel{} }
