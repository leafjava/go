package model

type Manager struct {
	ID       int64  `gorm:"primaryKey" json:"id"`
	Username string `json:"username"`
	Password string `json:"-"`
	RoleID   int64  `gorm:"column:role_id" json:"role_id"`
}

func (Manager) TableName() string {
	return "sq_managers"
}
