package main

import (
	"distribution-judge-from-db/config"
	"distribution-judge-from-db/docs"
	"distribution-judge-from-db/handler"
	"distribution-judge-from-db/repository"
	"distribution-judge-from-db/service"
	"log"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title 分布形态判断 API
// @version 1.0
// @description 基于数据库数据判断营养素摄入量分布形态的 API
// @host localhost:8080
// @BasePath /api
func main() {
	// 配置 Swagger 文档信息
	docs.SwaggerInfo.Title = "分布形态判断 API"
	docs.SwaggerInfo.Description = "基于数据库数据判断营养素摄入量分布形态的 API"
	docs.SwaggerInfo.Version = "1.0"
	docs.SwaggerInfo.Host = "localhost:8080"
	docs.SwaggerInfo.BasePath = "/api"
	docs.SwaggerInfo.Schemes = []string{"http"}
	// 初始化数据库连接
	db, err := config.NewDB()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// 初始化 repository
	nutrientRepo := repository.NewNutrientRepository(db)

	// 初始化 service
	judgeService := service.NewJudgeService(nutrientRepo)

	// 初始化 handler
	judgeHandler := handler.NewJudgeHandler(judgeService)

	// 设置 Gin 路由
	r := gin.Default()

	// API 路由
	api := r.Group("/api")
	{
		api.POST("/distribution/judge", judgeHandler.JudgeDistribution)
	}

	// Swagger 文档
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	log.Println("Server starting on :8080")
	log.Println("Swagger UI available at http://localhost:8080/swagger/index.html")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
