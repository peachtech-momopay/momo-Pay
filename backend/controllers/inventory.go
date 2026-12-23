package controllers

import (
	"errors"
	"log"
	"net/http"

	"backend/dto/request"
	"backend/middleware"
	"backend/services"

	"github.com/gin-gonic/gin"
)

type InventoryController struct {
	service services.InventoryService
}

func NewInventoryController(service services.InventoryService) *InventoryController {
	return &InventoryController{service: service}
}

// AddStock は POST /staff/stock。スタッフの店舗の商品の在庫を足し、足したあとの在庫数を返す（docs/api.md）。
// 店舗は body からは取らず、ミドルウェアが入れた store_id を使う（ほかの店の在庫を増やせないようにするため）
func (ctrl *InventoryController) AddStock(c *gin.Context) {
	var req request.AddStockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "barcode is required, add_quantity must be between 1 and 10000"})
		return
	}

	res, err := ctrl.service.AddStock(c.Request.Context(), middleware.StoreID(c), req)
	switch {
	case err == nil:
		c.JSON(http.StatusOK, res)
	case errors.Is(err, services.ErrProductNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	default:
		log.Printf("POST /staff/stock: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}
