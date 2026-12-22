package model

type Menu struct {
	ID     int64  `gorm:"primaryKey" json:"id"`
	Name   string `json:"name"`
	URL    string `gorm:"column:url" json:"url"`
	Sort   int    `json:"sort"`
	Status int8   `json:"status"`
}

func (Menu) TableName() string {
	return "sq_menu"
}
