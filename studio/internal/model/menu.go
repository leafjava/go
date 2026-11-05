// Package model 只放表结构。TableName 返回带 sq_ 前缀的物理表名。
// 不要嵌入 gorm.Model。那会多出 deleted_at，练习表和 dx111 的多数表都没有这一列。
package model

// Menu 对应 sq_menu，前台导航，不是后台侧栏。
type Menu struct {
	ID     int64  `gorm:"primaryKey" json:"id"`
	Name   string `json:"name"`
	URL    string `gorm:"column:url" json:"url"`
	Sort   int    `json:"sort"`
	Status int8   `json:"status"`
}

// TableName 返回物理表名。
func (Menu) TableName() string { return "sq_menu" }
