package model

// Setting 对应 sq_setting。业务不要直接查这张表，走 pkg/setting。
type Setting struct {
	ID      int64  `gorm:"primaryKey"`
	VarName string `gorm:"column:var_name"`
	Value   string `gorm:"column:value"`
	Status  string `gorm:"column:status"`
}

// TableName 返回物理表名。
func (Setting) TableName() string { return "sq_setting" }
