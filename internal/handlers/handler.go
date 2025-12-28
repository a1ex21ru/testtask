package handlers

import (
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) InitRoutes() *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger())

	wallet := router.Group("/api/v1")
	{
		wallet.POST("/wallet", h.Insert)
		wallet.GET("/wallets/:uuid", h.Get)
	}

	return router
}
