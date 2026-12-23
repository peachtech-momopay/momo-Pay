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

	// ログインのトークン（Supabase の JWT）を確かめるのに使う。無いと誰も API を呼べないので起動時に止める
	supabaseURL, err := config.SupabaseURL()
	if err != nil {
		log.Fatal(err)
	}
	supabaseJWTSecret, err := config.SupabaseJWTSecret()
	if err != nil {
		log.Fatal(err)
	}
	verifier, err := middleware.NewSupabaseVerifier(context.Background(), supabaseURL, supabaseJWTSecret)
	if err != nil {
		log.Fatal(err)
	}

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
	corsConfig.AddAllowHeaders("Authorization") // フロントが Supabase のトークンを付けて呼ぶため
	r.Use(cors.New(corsConfig))
	log.Printf("CORS: 許可するオリジン %v", corsConfig.AllowOrigins)

	userRepo := repositories.NewUserRepository(db)
	productRepo := repositories.NewProductRepository(db)

	paymentRepo := repositories.NewPaymentRepository(db)
	paymentService := services.NewPaymentService(productRepo, paymentRepo, services.NewStripeGateway(stripeSecretKey), stripeWebhookSecret)

	// 支払われないまま放置された pending の注文を、定期的に canceled にする（docs/database.md の「注文の状態」）
	go cancelStaleOrdersLoop(paymentService)

	registerRoutes(r, routeDeps{
		allowedIPs: allowedIPs,
		verifier:   verifier,
		users:      userRepo,
		auth:       controllers.NewAuthController(services.NewAuthService(userRepo)),
		product:    controllers.NewProductController(services.NewProductService(productRepo)),
		inventory:  controllers.NewInventoryController(services.NewInventoryService(productRepo)),
		payment:    controllers.NewPaymentController(paymentService),
	})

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
