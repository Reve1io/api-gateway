package main

import (
	"fmt"
	"pricehub-api-gateway/internal/auth"
	"pricehub-api-gateway/internal/cache"
	"pricehub-api-gateway/internal/client"
	"pricehub-api-gateway/internal/config"
	"pricehub-api-gateway/internal/handler"
	"pricehub-api-gateway/internal/infra"
	"pricehub-api-gateway/internal/job"
	"pricehub-api-gateway/internal/logger"
	"pricehub-api-gateway/internal/orchestrator"
	"pricehub-api-gateway/internal/utils"

	_ "pricehub-api-gateway/docs"

	swaggerFiles "github.com/swaggo/files"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/zap"
)

// @title           Swagger API Pricehub Gateway
// @version         1.0
// @description     This service represents: a single entry point for the system to discover components, a service request orchestrator, an authorization level and access policy, an aggregator and response normalizer.
// @termsOfService  http://swagger.io

// @host      192.168.0.16:5006
// @BasePath  /api/v1

// @securityDefinitions.apikey ApiKeyAuth
// @in                         header
// @name                       Authorization
// @description                Введите JWT-токен в формате: Bearer <ваш_токен>

func main() {
	if err := logger.Init("logs"); err != nil {
		panic(err)
	}
	defer logger.L.Sync()

	if err := godotenv.Load(); err != nil {
		fmt.Println("No .env file found, using environment variables")
	}

	cfg := config.LoadConfig()

	rdb := infra.NewRedis(cfg)

	redisCache := cache.NewRedisCache(rdb)
	dbclient := client.NewDBClient(cfg)
	dynamicClient := client.NewDynamicClient(cfg)
	uploadClient := client.NewUploadClient(cfg)

	orch := orchestrator.NewSearchOrchestrator(dbclient, redisCache)

	repo := job.NewRepository(rdb)
	queue := job.NewQueue(rdb)
	jobService := job.NewService(repo, queue)

	worker := job.NewWorker(
		queue,
		repo,
		dynamicClient,
		redisCache,
	)

	go worker.Start()

	h := handler.NewHandler(orch, jobService, uploadClient)

	r := gin.Default()

	utils.ShowManagerToken(cfg)
	utils.ShowAdminToken(cfg)

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	r.Use(auth.JWT(cfg.JWTSecret))

	api := r.Group("/api/v1")
	{
		api.POST("/api/v1/search/part", auth.RequireRoles("manager", "admin"), h.SearchPart)
		api.GET("/api/v1/search/:id", auth.RequireRoles("manager"), h.GetJob)
		api.POST("/api/v1/upload", auth.RequireRoles("admin"), h.Upload)
	}

	logger.L.Info("Server starting",
		zap.String("port", cfg.ServerPort),
	)

	r.Run(":" + cfg.ServerPort)
}
