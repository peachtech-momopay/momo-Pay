package main

import (
	"net/netip"

	"backend/controllers"
	"backend/middleware"

	"github.com/gin-gonic/gin"
)

// routeDeps は、ルートの登録に要るもの
type routeDeps struct {
	allowedIPs []netip.Prefix // 空なら IP では止めない
	verifier   middleware.TokenVerifier
	users      middleware.UserFinder

	auth      *controllers.AuthController
	product   *controllers.ProductController
	inventory *controllers.InventoryController
	payment   *controllers.PaymentController
}

// registerRoutes は、URL とハンドラの対応と、どこにどのミドルウェアをかけるかを決める（docs/backend.md）
func registerRoutes(r *gin.Engine, d routeDeps) {
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong"})
	})

	api := r.Group("/api/v1") // パスはすべて /api/v1 から始める（docs/api.md）

	// /webhooks/stripe はログイン不要（Stripe の署名で確かめる）なので、authed の外のここに置く
	api.POST("/webhooks/stripe", d.payment.StripeWebhook)

	// ログインが必要なルート。ハンドラは middleware.UserID(c) で呼んだ人を取る。
	// IPAllowlist は CORS（main.go の r.Use）より後ろなので、403 にも CORS のヘッダーが付く
	authed := api.Group("", middleware.IPAllowlist(d.allowedIPs), middleware.Auth(d.verifier))
	authed.GET("/me", d.auth.Me)
	authed.GET("/products/scan", d.product.Scan)
	authed.POST("/checkout", d.payment.Checkout)   // role では止めない（スタッフでも通す）
	authed.GET("/orders/:id", d.payment.GetOrder)  // 本人の注文だけを返す（ほかの人の注文は 404）
	authed.POST("/staff/claim", d.auth.ClaimStaff) // スタッフになる前に呼ぶので、下の staff には入れない

	// スタッフ用のルート（スタッフ以外は 403）。ハンドラは middleware.StoreID(c) で店舗を取る
	staff := authed.Group("/staff", middleware.RequireStaff(d.users))
	staff.GET("/products", d.product.ListForStaff)
	staff.POST("/products", d.product.CreateForStaff)
	staff.POST("/stock", d.inventory.AddStock)
}
