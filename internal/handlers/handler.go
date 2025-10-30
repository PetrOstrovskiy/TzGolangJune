package handlers

import (
	"TzGolangJune/internal/models"
	"TzGolangJune/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"log/slog"
	"net/http"
)

type Handler struct {
	service service.Service
}

func NewHandler(service service.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) CreateOperation(c *gin.Context) {
	var request models.WalletOperation
	if err := c.ShouldBindJSON(&request); err != nil {
		slog.Error("Ошибка записи данных")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Ошибка записи данных"})
		return
	}

	if _, err := uuid.Parse(request.ValletId); err != nil {
		slog.Error("Введен неверный UUID")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Введен неверный UUID"})
		return
	}

	if err := h.service.CreateOperation(&request); err != nil {
		slog.Error("Ошибка в создании запроса")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Ошибка в создании запроса"})
		return
	}

	slog.Info("Запись создана успешно")
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *Handler) GetBalance(c *gin.Context) {
	valletId := c.Param("uuid")

	if _, err := uuid.Parse(valletId); err != nil {
		slog.Error("Введен неверный UUID")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Введен неверный UUID"})
		return
	}

	balance, err := h.service.GetBalance(valletId)
	if err != nil {
		slog.Error("Ошибка получения баланса")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка получения баланса"})
		return
	}

	slog.Info("Кошелек найден успешно")
	c.JSON(http.StatusOK, gin.H{"balance": balance})
}
