package request

// CheckoutRequest は POST /checkout の JSON（docs/api.md）。
// 金額は受け取らない（Go が DB の価格で計算する）。
// items は1件以上、quantity は1以上でないと ShouldBindJSON が失敗する。
// 同じ product_id が2回来ていないかは binding では確かめられないので、services で確かめる
type CheckoutRequest struct {
	StoreID int64          `json:"store_id" binding:"required"`
	Items   []CheckoutItem `json:"items" binding:"required,min=1,dive"`
}

// CheckoutItem はカートの1行（どの商品を何個）
type CheckoutItem struct {
	ProductID int64 `json:"product_id" binding:"required"`
	Quantity  int   `json:"quantity" binding:"required,min=1"`
}
