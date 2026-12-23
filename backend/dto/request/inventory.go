package request

// AddStockRequest は POST /staff/stock の JSON（docs/api.md）。
// 店舗は受け取らず、ミドルウェアが入れた store_id を使う（ほかの店の在庫を増やせないようにするため）。
// AddQuantity に上限があるのは、個数の欄にバーコードを読み込んでしまったような入力ミスを止めるため
type AddStockRequest struct {
	Barcode     string `json:"barcode" binding:"required"`
	AddQuantity int    `json:"add_quantity" binding:"required,min=1,max=10000"`
}
