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

type ProductController struct {
	service services.ProductService
}

func NewProductController(service services.ProductService) *ProductController {
	return &ProductController{service: service}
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

// ListForStaff は GET /staff/products。スタッフの店舗の商品一覧を返す（docs/api.md）。
// 店舗はリクエストからは取らず、ミドルウェアが入れた store_id を使う（ほかの店の商品を見られないようにするため）
func (ctrl *ProductController) ListForStaff(c *gin.Context) {
	products, err := ctrl.service.ListByStore(c.Request.Context(), middleware.StoreID(c))
	if err != nil {
		log.Printf("GET /staff/products: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	c.JSON(http.StatusOK, products)
}
