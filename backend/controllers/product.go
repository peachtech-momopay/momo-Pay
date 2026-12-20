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

// CreateForStaff は POST /staff/products。スタッフの店舗に商品を登録し、201 で作った商品を返す（docs/api.md）。
// 店舗は body からは取らず、ミドルウェアが入れた store_id を使う（ほかの店に商品を作れないようにするため）
func (ctrl *ProductController) CreateForStaff(c *gin.Context) {
	var req request.CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "barcode must be 8 or 13 digits, name is required, price and quantity must be 0 or more, volume_ml must be 1 or more"})
		return
	}

	product, err := ctrl.service.Create(c.Request.Context(), middleware.StoreID(c), req)
	if errors.Is(err, services.ErrInvalidProductName) {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if errors.Is(err, services.ErrProductAlreadyExists) {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}
	if err != nil {
		log.Printf("POST /staff/products: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	c.JSON(http.StatusCreated, product)
}
