package handler

import (
	"api-gateway/internal/config"
	"api-gateway/internal/orchestrator"
	"api-gateway/internal/types"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	orch *orchestrator.SearchOrchestrator
}

func NewHandler(cfg config.Config) *Handler {
	return &Handler{
		orch: orchestrator.NewSearchOrchestrator(cfg),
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

	res, partial := h.orch.Search(c.Request.Context(), req.Items)

	c.JSON(http.StatusOK, gin.H{
		"meta": gin.H{
			"request_id": uuid.NewString(),
			"partial":    partial,
		},
		"data": res,
	})
}
