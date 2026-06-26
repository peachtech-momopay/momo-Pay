package controllers

import (
	"net/http"

	"backend/dto/request"
	"backend/usecases"

	"github.com/gin-gonic/gin"
)

type ProductController struct {
	usecase usecases.ProductUsecase
}

func NewProductController(usecase usecases.ProductUsecase) *ProductController {
	return &ProductController{usecase: usecase}
}

func (ctrl *ProductController) GetByBarcode(c *gin.Context) {
	req, err := request.NewGetProductByBarcode(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	product, err := ctrl.usecase.GetByBarcode(req.Barcode)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, product)
}
