package repository

import (
	"blog-plus/model"
	"gorm.io/gorm"
)

type BlogRepository interface {
	Create(blog *model.Blog) error
	FindByID(id uint) (*model.Blog, error)
	FindAll(page, pageSize int) ([]model.Blog, int64, error)
	Update(blog *model.Blog) error
	Delete(id uint) error
	FindByAuthor(authorID uint, page, pageSize int) ([]model.Blog, int64, error)
}

type blogRepository struct {
	db *gorm.DB
}

func NewBlogRepository(db *gorm.DB) BlogRepository {
	return &blogRepository{db: db}
}

func (r *blogRepository) Create(blog *model.Blog) error {
	return r.db.Create(blog).Error
}

func (r *blogRepository) FindByID(id uint) (*model.Blog, error) {
	var blog model.Blog
	err := r.db.Preload("Author").First(&blog, id).Error
	return &blog, err
}

func (r *blogRepository) FindAll(page, pageSize int) ([]model.Blog, int64, error) {
	var blogs []model.Blog
	var total int64

	offset := (page - 1) * pageSize

	err := r.db.Preload("Author").
		Offset(offset).
		Limit(pageSize).
		Find(&blogs).Error

	r.db.Model(&model.Blog{}).Count(&total)

	return blogs, total, err
}

func (r *blogRepository) Update(blog *model.Blog) error {
	return r.db.Save(blog).Error
}

func (r *blogRepository) Delete(id uint) error {
	return r.db.Delete(&model.Blog{}, id).Error
}

func (r *blogRepository) FindByAuthor(authorID uint, page, pageSize int) ([]model.Blog, int64, error) {
	var blogs []model.Blog
	var total int64

	offset := (page - 1) * pageSize

	err := r.db.Preload("Author").
		Where("author_id = ?", authorID).
		Offset(offset).
		Limit(pageSize).
		Find(&blogs).Error

	r.db.Model(&model.Blog{}).Where("author_id = ?", authorID).Count(&total)

	return blogs, total, err
}
