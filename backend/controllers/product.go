package controllers

import (
	"errors"
	"log"
	"net/http"

	"backend/dto/request"
	"backend/services"

	"github.com/gin-gonic/gin"
)

type ProductController struct {
	service services.ProductService
}

func NewProductController(service services.ProductService) *ProductController {
	return &ProductController{service: service}
}

func (ctrl *ProductController) GetByBarcode(c *gin.Context) {
	req, err := request.NewGetProductByBarcode(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	product, err := ctrl.service.GetByBarcode(req.Barcode)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, product)
}

// Scan は GET /products/scan。店舗とバーコードから商品を1件返す（docs/api.md）
func (ctrl *ProductController) Scan(c *gin.Context) {
	var q request.ScanQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "store_id and barcode are required"})
		return
	}

	product, err := ctrl.service.Scan(c.Request.Context(), q.StoreID, q.Barcode)
	if errors.Is(err, services.ErrProductNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	if err != nil {
		// DB のエラーの中身はクライアントに見せず、ログにだけ残す
		log.Printf("GET /products/scan: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	c.JSON(http.StatusOK, product)
}
