package model

type User struct {
	BaseModel
	Username string `gorm:"size:50;not null;unique" json:"username"`
	Password string `gorm:"size:255;not null" json:"-"`
	Email    string `gorm:"size:100;not null;unique" json:"email"`
	Avatar   string `gorm:"size:255" json:"avatar"`
	Status   int    `gorm:"default:1" json:"status"` // 1-正常 0-禁用
}

func (User) TableName() string {
	return "users"
}
