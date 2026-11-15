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

// ScanQuery は GET /products/scan のクエリ（?store_id=1&barcode=4900000000016）。
// どちらかが無い・store_id が数字でないときは、ShouldBindQuery が失敗する
type ScanQuery struct {
	StoreID int64  `form:"store_id" binding:"required"`
	Barcode string `form:"barcode" binding:"required"`
}
