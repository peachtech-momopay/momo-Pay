package main

import (
	"context"
	"log"
	"os"

	"backend/config"
	"backend/controllers"
	"backend/middleware"
	"backend/repositories"
	"backend/usecases"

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
	log.Printf("DevAuth: すべてのリクエストを開発用ユーザー %s（store_id=1）として扱います", devUserID)

	db, err := config.NewDB(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	r := gin.Default()

	productRepo := repositories.NewProductRepository(db)
	productUsecase := usecases.NewProductUsecase(productRepo)
	productCtrl := controllers.NewProductController(productUsecase)

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong"})
	})

	api := r.Group("/api")
	{
		// /webhooks/stripe はログイン不要（Stripe の署名で確かめる）なので、authed の外のここに置く

		// ログインが必要なルート。ハンドラは middleware.UserID(c)・middleware.StoreID(c) で呼んだ人を取る
		authed := api.Group("")
		authed.Use(middleware.DevAuth(devUserID, 1)) // BE-2 で本物の認証に差し替える
		{
			product := authed.Group("/product")
			{
				product.GET("/:barcode", productCtrl.GetByBarcode)
			}
		}
	}

	r.Run(":8080")
}
