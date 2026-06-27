package request

import (
	"errors"

	"github.com/gin-gonic/gin"
)

type GetProductByBarcode struct {
	Barcode string
}

func NewGetProductByBarcode(c *gin.Context) (*GetProductByBarcode, error) {
	r := &GetProductByBarcode{
		Barcode: c.Param("barcode"),
	}
	if r.Barcode == "" {
		return nil, errors.New("barcode is required")
	}
	return r, nil
}
