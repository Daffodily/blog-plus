package controller

import (
	"blog-plus/model"
	"blog-plus/service"
	"blog-plus/utils"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

type BlogController struct {
	blogService service.BlogService
}

func NewBlogController(blogService service.BlogService) *BlogController {
	return &BlogController{blogService: blogService}
}

type CreateBlogRequest struct {
	Title   string `json:"title" binding:"required"`
	Content string `json:"content" binding:"required"`
	Tags    string `json:"tags"`
}

func (c *BlogController) CreateBlog(ctx *gin.Context) {
	var req CreateBlogRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.RespondWithError(ctx, http.StatusBadRequest, err.Error())
		return
	}

	userID, exists := ctx.Get("userID")
	if !exists {
		utils.RespondWithError(ctx, http.StatusUnauthorized, "unauthorized")
		return
	}

	blog := &model.Blog{
		Title:    req.Title,
		Content:  req.Content,
		AuthorID: userID.(uint),
		Tags:     req.Tags,
	}

	if err := c.blogService.CreateBlog(blog); err != nil {
		utils.RespondWithError(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondWithSuccess(ctx, gin.H{
		"blog": blog,
	})
}

func (c *BlogController) GetBlog(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		utils.RespondWithError(ctx, http.StatusBadRequest, "invalid blog ID")
		return
	}

	blog, err := c.blogService.GetBlogByID(uint(id))
	if err != nil {
		utils.RespondWithError(ctx, http.StatusNotFound, "blog not found")
		return
	}

	utils.RespondWithSuccess(ctx, gin.H{
		"blog": blog,
	})
}

func (c *BlogController) ListBlogs(ctx *gin.Context) {
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(ctx.DefaultQuery("pageSize", "10"))

	blogs, total, err := c.blogService.GetAllBlogs(page, pageSize)
	if err != nil {
		utils.RespondWithError(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondWithSuccess(ctx, gin.H{
		"blogs": blogs,
		"total": total,
		"page":  page,
	})
}

func (c *BlogController) UpdateBlog(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		utils.RespondWithError(ctx, http.StatusBadRequest, "invalid blog ID")
		return
	}

	var req struct {
		Title   string `json:"title"`
		Content string `json:"content"`
		Status  int    `json:"status"`
		Tags    string `json:"tags"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.RespondWithError(ctx, http.StatusBadRequest, err.Error())
		return
	}

	blog, err := c.blogService.GetBlogByID(uint(id))
	if err != nil {
		utils.RespondWithError(ctx, http.StatusNotFound, "blog not found")
		return
	}

	// 验证用户是否有权限修改
	userID, exists := ctx.Get("userID")
	if !exists || blog.AuthorID != userID.(uint) {
		utils.RespondWithError(ctx, http.StatusForbidden, "permission denied")
		return
	}

	if req.Title != "" {
		blog.Title = req.Title
	}
	if req.Content != "" {
		blog.Content = req.Content
	}
	if req.Status >= 0 {
		blog.Status = req.Status
	}
	if req.Tags != "" {
		blog.Tags = req.Tags
	}

	if err := c.blogService.UpdateBlog(blog); err != nil {
		utils.RespondWithError(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondWithSuccess(ctx, gin.H{
		"blog": blog,
	})
}

func (c *BlogController) DeleteBlog(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		utils.RespondWithError(ctx, http.StatusBadRequest, "invalid blog ID")
		return
	}

	blog, err := c.blogService.GetBlogByID(uint(id))
	if err != nil {
		utils.RespondWithError(ctx, http.StatusNotFound, "blog not found")
		return
	}

	// 验证用户是否有权限删除
	userID, exists := ctx.Get("userID")
	if !exists || blog.AuthorID != userID.(uint) {
		utils.RespondWithError(ctx, http.StatusForbidden, "permission denied")
		return
	}

	if err := c.blogService.DeleteBlog(uint(id)); err != nil {
		utils.RespondWithError(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondWithSuccess(ctx, gin.H{
		"message": "blog deleted successfully",
	})
}

func (c *BlogController) ListUserBlogs(ctx *gin.Context) {
	userID, exists := ctx.Get("userID")
	if !exists {
		utils.RespondWithError(ctx, http.StatusUnauthorized, "unauthorized")
		return
	}

	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(ctx.DefaultQuery("pageSize", "10"))

	blogs, total, err := c.blogService.GetUserBlogs(userID.(uint), page, pageSize)
	if err != nil {
		utils.RespondWithError(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondWithSuccess(ctx, gin.H{
		"blogs": blogs,
		"total": total,
		"page":  page,
	})
}
