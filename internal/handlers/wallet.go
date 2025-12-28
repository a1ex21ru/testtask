package handlers

import (
	"context"
	"net/http"

	"testtask/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Service interface {
	Create(ctx context.Context, wallet *models.Wallet) error
	Update(ctx context.Context, wallet *models.Wallet) error
	GetByID(ctx context.Context, uuid uuid.UUID) (*models.Wallet, error)
	Validate(wallet models.Wallet) error
}

func (h *Handler) Insert(c *gin.Context) {

	wallet := models.Wallet{}

	err := c.BindJSON(&wallet)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "bad request",
		})
		return
	}

	if err = h.service.Validate(wallet); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	if wallet.ID == nil {
		if err = h.service.Create(c.Request.Context(), &wallet); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}
	} else {
		if err = h.service.Update(c.Request.Context(), &wallet); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}
	}

	c.JSON(http.StatusCreated, gin.H{
		"data": wallet,
	})

	return
}

func (h *Handler) Get(c *gin.Context) {

	uuidStr := c.Param("uuid")

	walletID, err := uuid.Parse(uuidStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid uuid",
		})
		return
	}

	wallet, err := h.service.GetByID(c.Request.Context(), walletID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": &wallet,
	})
	return
}
