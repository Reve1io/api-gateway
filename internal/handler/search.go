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
