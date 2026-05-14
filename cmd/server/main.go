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

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"go.uber.org/zap"
)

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

	r.Use(auth.JWT(cfg.JWTSecret))

	r.POST("/api/v1/search/part", auth.RequireRoles("manager", "admin"), h.SearchPart)
	r.GET("/api/v1/search/:id", auth.RequireRoles("manager"), h.GetJob)

	r.POST("/api/v1/upload", auth.RequireRoles("admin"), h.Upload)

	logger.L.Info("Server starting",
		zap.String("port", cfg.ServerPort),
	)

	r.Run(":" + cfg.ServerPort)
}
