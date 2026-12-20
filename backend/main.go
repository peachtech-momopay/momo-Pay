package main

import (
	"context"
	"log"
	"os"
	"time"

	"backend/config"
	"backend/controllers"
	"backend/middleware"
	"backend/repositories"
	"backend/services"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	config.LoadEnv()

	// DevAuth（仮の認証）を使っている間の起動時チェック。BE-2 で本物の認証に差し替えたら消す
	if os.Getenv("APP_ENV") == "production" {
		log.Fatal("本番では DevAuth を使えません。BE-2 の本物の認証に差し替えてください")
	}
	devUserID := os.Getenv("DEV_USER_ID")
	if devUserID == "" {
		log.Fatal("DEV_USER_ID が未設定です（supabase/seed.sql の開発用ユーザーの id）")
	}
	log.Printf("DevAuth: すべてのリクエストを開発用ユーザー %s（store_id=1）として扱います", devUserID) //nolint:gosec // 起動する人が決める環境変数で、リクエストからは入らない

	// POST /checkout で PaymentIntent を作るのに使う。無いと決済できないので起動時に止める
	stripeSecretKey := os.Getenv("STRIPE_SECRET_KEY")
	if stripeSecretKey == "" {
		log.Fatal("STRIPE_SECRET_KEY が未設定です（Stripe ダッシュボードのテスト環境の sk_test_…）")
	}

	// Webhook の署名を確かめるのに使う。無いとどの通知も受け取れず、注文が paid にならないので起動時に止める
	stripeWebhookSecret := os.Getenv("STRIPE_WEBHOOK_SECRET")
	if stripeWebhookSecret == "" {
		log.Fatal("STRIPE_WEBHOOK_SECRET が未設定です（stripe listen が表示する whsec_…）")
	}

	db, err := config.NewDB(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	r := gin.Default()

	// 呼んだ人の IP（c.ClientIP()）の取り方（INF-6）。X-Forwarded-For は呼ぶ側が好きな値を書けるので、どのプロキシも信用しない。
	// CLIENT_IP_HEADER を設定したら、デプロイ先のプロキシが書き込むそのヘッダーの IP を使う（Render なら True-Client-IP など）
	if err := r.SetTrustedProxies(nil); err != nil {
		log.Fatal(err)
	}
	if h := config.ClientIPHeader(); h != "" {
		r.TrustedPlatform = h
		log.Printf("ClientIP: %s ヘッダーの IP を呼んだ人の IP として使います", h)
	}

	// API を呼んでよい IP（INF-6）。未設定なら制限しない
	allowedIPs, err := config.AllowedIPs()
	if err != nil {
		log.Fatal(err)
	}
	if len(allowedIPs) > 0 {
		log.Printf("ALLOWED_IPS: %v 以外からの API は 403 にします（/webhooks/stripe と /ping は除く）", allowedIPs)
	}

	// ブラウザのフロントから呼んでよいオリジン（CORS）。許可していないオリジンからの呼び出しは 403 になる。
	// Stripe の Webhook のようにブラウザ以外から来るリクエストには Origin が無いので、ここでは止まらない
	corsConfig := cors.DefaultConfig()
	corsConfig.AllowOrigins = config.AllowedOrigins()
	corsConfig.AddAllowHeaders("Authorization") // BE-2 でフロントが Supabase のトークンを付けて呼ぶため
	r.Use(cors.New(corsConfig))
	log.Printf("CORS: 許可するオリジン %v", corsConfig.AllowOrigins)

	productRepo := repositories.NewProductRepository(db)
	productService := services.NewProductService(productRepo)
	productCtrl := controllers.NewProductController(productService)

	paymentRepo := repositories.NewPaymentRepository(db)
	paymentService := services.NewPaymentService(productRepo, paymentRepo, services.NewStripeGateway(stripeSecretKey), stripeWebhookSecret)
	paymentCtrl := controllers.NewPaymentController(paymentService)

	// 支払われないまま放置された pending の注文を、定期的に canceled にする（docs/database.md の「注文の状態」）
	go cancelStaleOrdersLoop(paymentService)

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong"})
	})

	api := r.Group("/api/v1") // パスはすべて /api/v1 から始める（docs/api.md）
	{
		// /webhooks/stripe はログイン不要（Stripe の署名で確かめる）なので、authed の外のここに置く
		api.POST("/webhooks/stripe", paymentCtrl.StripeWebhook)

		// ログインが必要なルート。ハンドラは middleware.UserID(c)・middleware.StoreID(c) で呼んだ人を取る
		// IPAllowlist は CORS（r.Use）より後ろなので、403 にも CORS のヘッダーが付く
		authed := api.Group("")
		authed.Use(middleware.IPAllowlist(allowedIPs))
		authed.Use(middleware.DevAuth(devUserID, 1)) // BE-2 で本物の認証に差し替える
		{
			authed.GET("/products/scan", productCtrl.Scan)
			authed.POST("/checkout", paymentCtrl.Checkout)  // role では止めない（スタッフでも通す）
			authed.GET("/orders/:id", paymentCtrl.GetOrder) // 本人の注文だけを返す（ほかの人の注文は 404）

			// スタッフ用のルート。BE-2 で RequireStaff（スタッフ以外は 403）を付ける
			staff := authed.Group("/staff")
			{
				staff.GET("/products", productCtrl.ListForStaff)
				staff.POST("/products", productCtrl.CreateForStaff)
			}
		}
	}

	// PORT のポートで待ち受ける（未設定なら 8080）
	if err := r.Run(":" + config.Port()); err != nil {
		log.Fatal(err)
	}
}

// 放置された注文を探す間隔と、pending のまま何分たったら放置とみなすか
const (
	staleOrderCheckInterval = 10 * time.Minute
	staleOrderAge           = 60 * time.Minute
)

// cancelStaleOrdersLoop は、staleOrderCheckInterval ごとに CancelStaleOrders を呼ぶ。サーバーが止まるまで続く
func cancelStaleOrdersLoop(paymentService services.PaymentService) {
	ticker := time.NewTicker(staleOrderCheckInterval)
	defer ticker.Stop()
	for range ticker.C {
		ctx, cancel := context.WithTimeout(context.Background(), staleOrderCheckInterval/2)
		n, err := paymentService.CancelStaleOrders(ctx, staleOrderAge)
		cancel()
		if err != nil {
			log.Printf("cancel stale orders: %v", err)
			continue
		}
		if n > 0 {
			log.Printf("cancel stale orders: %d 件の注文を canceled にしました", n) //nolint:gosec // n は件数（int）で、外から入る文字列は含まない
		}
	}
}
