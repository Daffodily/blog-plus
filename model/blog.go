package model

type Blog struct {
	BaseModel
	Title    string `gorm:"size:255;not null" json:"title"`
	Content  string `gorm:"type:text;not null" json:"content"`
	AuthorID uint   `gorm:"not null" json:"author_id"`
	Author   User   `gorm:"foreignKey:AuthorID" json:"author"`
	Status   int    `gorm:"default:0" json:"status"` // 0-草稿 1-已发布
	Tags     string `gorm:"size:255" json:"tags"`
}

func (Blog) TableName() string {
	return "blogs"
}
