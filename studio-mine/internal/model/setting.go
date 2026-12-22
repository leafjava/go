package model

type Setting struct {
	ID      int64  `gorm:"primaryKey"`
	VarName string `gorm:"column:var_name"`
	Value   string `gorm:"column:value"`
	Status  string `gorm:"column:status"`
}

func (Setting) TableName() string {
	return "sq_setting"
}
