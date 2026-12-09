package test

import "echo-template/pkg/gorm/model"

// Item 是测试模块的原始数据模型（无 GORM）。
type Item struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// GormItem 是内嵌 BaseModel 的 GORM 模型示例。
type GormItem struct {
	model.BaseModel

	Name        string `gorm:"size:255;not null;index" json:"name"`
	Description string `gorm:"size:1024" json:"description"`
}

// TableName 指定 GORM 表名，确保与现有 Item 概念对应。
func (GormItem) TableName() string {
	return "items"
}

// CreateGormItemRequest 是创建示例记录的请求体。
type CreateGormItemRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}
