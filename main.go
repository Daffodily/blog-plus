package main

import (
	"blog-plus/configs"
	"blog-plus/routes"
	"blog-plus/utils"
	"fmt"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"log"
)

func main() {
	// 加载配置
	cfg, err := configs.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 初始化数据库
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=True&loc=Local",
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.DBName,
		cfg.Database.Charset,
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		log.Fatalf("Failed to connect database: %v", err)
	}

	// 自动迁移
	if err := db.AutoMigrate(&model.User{}, &model.Blog{}); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	// 初始化JWT工具
	jwtUtil := utils.NewJWTUtil(cfg.JWT.Secret, cfg.JWT.Expires)

	// 设置Gin模式
	gin.SetMode(cfg.Server.Mode)

	// 设置路由
	r := routes.SetupRoutes(db, jwtUtil)

	// 启动服务
	if err := r.Run(fmt.Sprintf(":%d", cfg.Server.Port)); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
