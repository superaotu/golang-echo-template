package model

import (
	"time"

	"gorm.io/gorm"
)

// BaseModel 提供通用的 GORM 模型基字段。
// 推荐业务模块的内嵌此结构，保持字段统一。
type BaseModel struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deletedAt,omitempty"`
}
