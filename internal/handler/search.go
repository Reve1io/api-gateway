package handler

import (
	"net/http"
	"pricehub-api-gateway/internal/client"
	"pricehub-api-gateway/internal/job"
	"pricehub-api-gateway/internal/logger"
	"pricehub-api-gateway/internal/orchestrator"
	"pricehub-api-gateway/internal/types"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"go.uber.org/zap"
)

type Handler struct {
	orch   *orchestrator.SearchOrchestrator
	jobs   *job.Service
	upload *client.UploadClient
}

func NewHandler(orch *orchestrator.SearchOrchestrator, jobs *job.Service, upload *client.UploadClient) *Handler {
	return &Handler{
		orch:   orch,
		jobs:   jobs,
		upload: upload,
	}
}

// SearchPart godoc
// @Summary      Поиск запчастей по списку
// @Description  Принимает список позиций для поиска, возвращает найденные предложения и ID фоновой задачи, если часть позиций ушла в доработку.
// @Tags         search
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        request  body      object{items=[]types.Item}  true  "Список элементов для поиска"
// @Success      200      {object}  object{meta=object{job_id=string,status=string,request_id=string,partial=bool},data=[]model.Offer} "Успешный ответ со списком офферов"
// @Failure      400      {object}  map[string]string "Неверный формат JSON запроса"
// @Failure      500      {object}  map[string]string "Внутренняя ошибка при создании задачи"
// @Router       /api/v1/search/part [post]
func (h *Handler) SearchPart(c *gin.Context) {
	var req struct {
		Items []types.Item `json:"items"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	logger.L.Info("Incoming serach request from client",
		zap.Any("row", req),
	)

	res, missed, partial := h.orch.Search(c.Request.Context(), req.Items)

	var jobID string

	if len(missed) > 0 {
		job, err := h.jobs.Create(missed, res)

		logger.L.Info("Job created",
			zap.Any("job id", jobID),
			zap.Any("items count in job", len(missed)),
		)

		if err == nil {
			jobID = job.ID
		}
	}

	job, err := h.jobs.Create(req.Items, res)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"meta": gin.H{
			"job_id":     jobID,
			"status":     job.Status,
			"request_id": uuid.NewString(),
			"partial":    partial,
		},
		"data": res,
	})

	logger.L.Info("response partial returned",
		zap.Any("job_id", job.ID),
		zap.Any("offers_count", len(job.Data)),
		zap.Any("partial", job.Partial),
	)
}

// GetJob godoc
// @Summary      Получить статус и данные фоновой задачи поиска
// @Description  Возвращает текущее состояние фоновой задачи, собранные офферы и возникшие ошибки по её ID.
// @Tags         search
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id   path      string  true  "ID фоновой задачи (UUID)"
// @Success      200  {object}  object{meta=object{job_id=string,status=string,partial=bool},data=[]model.Offer,errors=[]string} "Данные по задаче"
// @Failure      404  {object}  map[string]string "Задача с таким ID не найдена"
// @Router       /api/v1/search/{id} [get]
func (h *Handler) GetJob(c *gin.Context) {
	id := c.Param("id")

	job, err := h.jobs.Get(id)
	if err != nil {
		c.JSON(404, gin.H{
			"error": "Job not found",
		})
		return
	}

	c.JSON(200, gin.H{
		"meta": gin.H{
			"job_id":  job.ID,
			"status":  job.Status,
			"partial": job.Partial,
		},
		"data":   job.Data,
		"errors": job.Errors,
	})

	logger.L.Info("response returned",
		zap.Any("job_id", job.ID),
		zap.Any("offers_count", len(job.Data)),
		zap.Any("partial", job.Partial),
	)
}
