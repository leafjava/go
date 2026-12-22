package model

import "time"

type Post struct {
	ID        int64     `gorm:"primaryKey" json:"id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	HotNum    int       `gorm:"column:hot_num" json:"hot_num"`
	Status    int8      `json:"status"`
	CreatedAt time.Time `gorm:"column:created_at" json:"created_at"`
}

func (Post) TableName() string {
	return "sq_post"
}
