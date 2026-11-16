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

type PaymentController struct {
	service services.PaymentService
}

func NewPaymentController(service services.PaymentService) *PaymentController {
	return &PaymentController{service: service}
}

// Checkout は POST /checkout。注文（pending）を作り、Stripe の client_secret を返す（docs/api.md）。
// 買った人はミドルウェアが入れた user_id を使う。role では止めない（スタッフに買わせないのはフロントの役目）
func (ctrl *PaymentController) Checkout(c *gin.Context) {
	var req request.CheckoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "store_id and items are required, quantity must be 1 or more"})
		return
	}

	res, err := ctrl.service.Checkout(c.Request.Context(), middleware.UserID(c), req)

	var outOfStock *services.OutOfStockError
	switch {
	case err == nil:
		c.JSON(http.StatusOK, res)
	case errors.As(err, &outOfStock):
		// どの商品が足りないかをフロントに伝える
		c.JSON(http.StatusConflict, gin.H{"error": outOfStock.Error(), "product_id": outOfStock.ProductID})
	case errors.Is(err, services.ErrDuplicateProduct),
		errors.Is(err, services.ErrProductNotFound),
		errors.Is(err, services.ErrBelowMinimumAmount):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, services.ErrPaymentProvider):
		// Stripe のエラーの中身はクライアントに見せず、ログにだけ残す
		log.Printf("POST /checkout: %v", err)
		c.JSON(http.StatusBadGateway, gin.H{"error": services.ErrPaymentProvider.Error()})
	default:
		log.Printf("POST /checkout: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}
