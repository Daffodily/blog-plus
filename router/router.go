package router

import (
	"blog-plus/controller"
	"blog-plus/middlewares"
	"blog-plus/service"
	"blog-plus/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRoutes(db *gorm.DB, jwtUtil utils.JWTUtil) *gin.Engine {
	r := gin.Default()

	// 初始化仓库
	userRepo := repository.NewUserRepository(db)
	blogRepo := repository.NewBlogRepository(db)

	// 初始化服务
	authService := service.NewAuthService(userRepo, jwtUtil)
	blogService := service.NewBlogService(blogRepo)

	// 初始化控制器
	authController := controller.NewAuthController(authService)
	blogController := controller.NewBlogController(blogService)

	// 公共路由
	api := r.Group("/api")
	{
		api.POST("/register", authController.Register)
		api.POST("/login", authController.Login)

		// 需要认证的路由
		auth := api.Group("/")
		auth.Use(middlewares.AuthMiddleware(jwtUtil))
		{
			// 博客相关路由
			auth.GET("/blogs", blogController.ListBlogs)
			auth.GET("/blogs/:id", blogController.GetBlog)
			auth.POST("/blogs", blogController.CreateBlog)
			auth.PUT("/blogs/:id", blogController.UpdateBlog)
			auth.DELETE("/blogs/:id", blogController.DeleteBlog)
			auth.GET("/user/blogs", blogController.ListUserBlogs)
		}
	}

	return r
}
