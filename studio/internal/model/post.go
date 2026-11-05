package model

import "time"

// Post 对应练习库的 sq_post。
// 真仓库文章也在 sq_post。视频表 sq_video 没有 status，已发布看 progress_status = 3。
// 这张练习表是自己建的，用 status = 1 表示已发布。
type Post struct {
	ID        int64     `gorm:"primaryKey" json:"id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	HotNum    int       `gorm:"column:hot_num" json:"hot_num"`
	Status    int8      `json:"status"`
	CreatedAt time.Time `gorm:"column:created_at" json:"created_at"`
}

// TableName 返回物理表名。
func (Post) TableName() string { return "sq_post" }
