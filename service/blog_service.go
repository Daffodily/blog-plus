package service

import (
	"blog-plus/model"
	"blog-plus/repository"
	"errors"
)

type BlogService interface {
	CreateBlog(blog *model.Blog) error
	GetBlogByID(id uint) (*model.Blog, error)
	GetAllBlogs(page, pageSize int) ([]model.Blog, int64, error)
	UpdateBlog(blog *model.Blog) error
	DeleteBlog(id uint) error
	GetUserBlogs(userID uint, page, pageSize int) ([]model.Blog, int64, error)
}

type blogService struct {
	blogRepo repository.BlogRepository
}

func NewBlogService(blogRepo repository.BlogRepository) BlogService {
	return &blogService{blogRepo: blogRepo}
}

func (s *blogService) CreateBlog(blog *model.Blog) error {
	return s.blogRepo.Create(blog)
}

func (s *blogService) GetBlogByID(id uint) (*model.Blog, error) {
	return s.blogRepo.FindByID(id)
}

func (s *blogService) GetAllBlogs(page, pageSize int) ([]model.Blog, int64, error) {
	return s.blogRepo.FindAll(page, pageSize)
}

func (s *blogService) UpdateBlog(blog *model.Blog) error {
	return s.blogRepo.Update(blog)
}

func (s *blogService) DeleteBlog(id uint) error {
	return s.blogRepo.Delete(id)
}

func (s *blogService) GetUserBlogs(userID uint, page, pageSize int) ([]model.Blog, int64, error) {
	return s.blogRepo.FindByAuthor(userID, page, pageSize)
}
