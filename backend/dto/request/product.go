package request

// ScanQuery は GET /products/scan のクエリ（?store_id=1&barcode=4900000000016）。
// どちらかが無い・store_id が数字でないときは、ShouldBindQuery が失敗する
type ScanQuery struct {
	StoreID int64  `form:"store_id" binding:"required"`
	Barcode string `form:"barcode" binding:"required"`
}
