package model

// Manager 对应 sq_managers。Password 不出现在 JSON 里。
type Manager struct {
	ID       int64  `gorm:"primaryKey" json:"id"`
	Username string `json:"username"`
	Password string `json:"-"`
	RoleID   int64  `gorm:"column:role_id" json:"role_id"`
}

// TableName 返回物理表名。
func (Manager) TableName() string { return "sq_managers" }
