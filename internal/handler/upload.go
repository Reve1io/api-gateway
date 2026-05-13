package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *Handler) Upload(c *gin.Context) {

	var payload interface{}

	if err := c.ShouldBindJSON(&payload); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid json",
		})

		return
	}

	var resp interface{}

	err := h.upload.Upload(
		c.Request.Context(),
		payload,
		&resp,
	)

	if err != nil {

		c.JSON(http.StatusBadGateway, gin.H{
			"error": err.Error(),
		})

		return
	}

	c.JSON(http.StatusOK, resp)
}
