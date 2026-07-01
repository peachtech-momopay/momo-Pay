package main

import (
	"backend/controllers"
	"backend/repositories"
	"backend/usecases"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	productRepo := repositories.NewProductRepository()
	productUsecase := usecases.NewProductUsecase(productRepo)
	productCtrl := controllers.NewProductController(productUsecase)

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong"})
	})

	api := r.Group("/api")
	{
		product := api.Group("/product")
		{
			product.GET("/:barcode", productCtrl.GetByBarcode)
		}
	}

	r.Run(":8080")
}
