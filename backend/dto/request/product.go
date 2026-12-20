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
// ポインタなら、送られなかったとき（nil）だけ required で弾き、0 円・在庫 0 は通せる。
// Barcode は数字だけの JAN 8桁か13桁（DB の products_barcode_check と同じ）。
// Name は容量を含めないシリーズ名（「いろはす」）。空白だけの名前は services で弾く。
// VolumeML は容量（ml）。容量で分かれない商品は送らない（null）。送るなら1以上
type CreateProductRequest struct {
	Barcode  string `json:"barcode" binding:"required,number,len=8|len=13"`
	Name     string `json:"name" binding:"required"`
	VolumeML *int   `json:"volume_ml" binding:"omitempty,min=1"`
	Price    *int   `json:"price" binding:"required,min=0"`
	Quantity *int   `json:"quantity" binding:"required,min=0"`
}
