package model

import (
	"time"

	"github.com/google/uuid"
)

// CustomerSegmentModel 对应客户分群的显式成员关系。
// included=true 表示手工加入；included=false 表示从动态筛选结果中排除。
type CustomerSegmentMemberModel struct {
	TenantID   uuid.UUID  `gorm:"column:tenant_id;type:uuid;not null;primaryKey" json:"tenant_id"`
	SegmentID  uuid.UUID  `gorm:"column:segment_id;type:uuid;not null;primaryKey" json:"segment_id"`
	CustomerID uuid.UUID  `gorm:"column:customer_id;type:uuid;not null;primaryKey" json:"customer_id"`
	Included   bool       `gorm:"column:included;type:boolean;not null;default:true" json:"included"`
	CreatedBy  *uuid.UUID `gorm:"column:created_by;type:uuid" json:"created_by,omitempty"`
	CreatedAt  time.Time  `gorm:"column:created_at;type:timestamptz;not null;default:now()" json:"created_at"`
}

func (CustomerSegmentMemberModel) TableName() string { return "customer_segment_members" }
