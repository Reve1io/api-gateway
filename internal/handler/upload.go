package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Upload godoc
// @Summary      Проксирование загрузки данных
// @Description  Принимает произвольный JSON-пакет, передает его во внешний сервис загрузки и возвращает полученный оттуда ответ.
// @Tags         upload
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        payload  body      object  true  "Любой валидный JSON-объект для загрузки"
// @Success      200      {object}  object        "Успешный ответ от внешнего сервиса"
// @Failure      400      {object}  map[string]string "Неверный формат исходного JSON"
// @Failure      502      {object}  map[string]string "Ошибка шлюза (внешний сервис вернул ошибку)"
// @Router       /api/v1/upload [post]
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
