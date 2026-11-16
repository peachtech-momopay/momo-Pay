package request

// ScanQuery は GET /products/scan のクエリ（?store_id=1&barcode=4900000000016）。
// どちらかが無い・store_id が数字でないときは、ShouldBindQuery が失敗する
type ScanQuery struct {
	StoreID int64  `form:"store_id" binding:"required"`
	Barcode string `form:"barcode" binding:"required"`
}

// CreateProductRequest は POST /staff/products の JSON（docs/api.md）。
// 店舗はリクエストでは受け取らず、ミドルウェアが入れた store_id を使う（ほかの店の商品を作れないようにするため）。
// Price・Quantity をポインタにしているのは、int だと 0 が「未入力」と同じ扱いになり required で弾かれるため。
// ポインタなら、送られなかったとき（nil）だけ required で弾き、0 円・在庫 0 は通せる
type CreateProductRequest struct {
	Barcode  string `json:"barcode" binding:"required"`
	Name     string `json:"name" binding:"required"`
	Price    *int   `json:"price" binding:"required,min=0"`
	Quantity *int   `json:"quantity" binding:"required,min=0"`
}
