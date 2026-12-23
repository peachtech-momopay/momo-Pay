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

// GetOrder は GET /orders/{id}。呼んだ人の注文の状態と合計を返す（docs/api.md）。
// 完了画面が、Webhook で paid（または refunded）になるのを数秒おきに呼んで待つ。
// 存在しない注文・ほかの人の注文・id が UUID の形でないときは、どれも同じ 404 にする（注文があることを教えない）
func (ctrl *PaymentController) GetOrder(c *gin.Context) {
	var uri request.OrderURI
	if err := c.ShouldBindUri(&uri); err != nil {
		// 400 にはしない。形がおかしい id の注文は、どのみち存在しない
		c.JSON(http.StatusNotFound, gin.H{"error": services.ErrOrderNotFound.Error()})
		return
	}

	res, err := ctrl.service.GetOrder(c.Request.Context(), middleware.UserID(c), uri.ID)
	switch {
	case err == nil:
		c.JSON(http.StatusOK, res)
	case errors.Is(err, services.ErrOrderNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	default:
		log.Printf("GET /orders/%s: %v", uri.ID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}

// maxWebhookBodyBytes は、Webhook で読むボディの上限。Stripe の通知は数KBなので十分に大きい。
// ログイン不要のルートなので、巨大なボディでメモリを使い切られないように上限を付ける
const maxWebhookBodyBytes = 64 << 10

// StripeWebhook は POST /webhooks/stripe。Stripe からの通知を受ける（docs/api.md）。
// ログイン不要（認証ミドルウェアの外）。本物の通知かどうかは service が Stripe-Signature で確かめる。
// 署名の確認には生のボディが要るので、ShouldBindJSON などで先に読まず、GetRawData で読んだまま渡す
func (ctrl *PaymentController) StripeWebhook(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxWebhookBodyBytes)
	payload, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "cannot read body"})
		return
	}

	err = ctrl.service.HandleStripeWebhook(c.Request.Context(), payload, c.GetHeader("Stripe-Signature"))
	switch {
	case err == nil:
		// 在庫不足・知らない注文・2回目の通知も、ここに来る（送り直してもらっても結果は変わらない）
		c.Status(http.StatusOK)
	case errors.Is(err, services.ErrInvalidSignature):
		// 鍵の設定ミスや API バージョンの違いでもここに来るので、理由はログに残す
		log.Printf("POST /webhooks/stripe: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": services.ErrInvalidSignature.Error()})
	default:
		// DB の失敗・返金の失敗など。500 を返すと Stripe が送り直してくれる
		log.Printf("POST /webhooks/stripe: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}
