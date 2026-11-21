package request

// CheckoutRequest は POST /checkout の JSON（docs/api.md）。
// 金額は受け取らない（Go が DB の価格で計算する）。
// items は1件以上、quantity は1以上でないと ShouldBindJSON が失敗する。
// 同じ product_id が2回来ていないかは binding では確かめられないので、services で確かめる
type CheckoutRequest struct {
	StoreID int64          `json:"store_id" binding:"required"`
	Items   []CheckoutItem `json:"items" binding:"required,min=1,dive"`
}

// OrderURI は GET /orders/{id} の URL の id（docs/api.md）。
// UUID の形（小文字の 8-4-4-4-12）でないと ShouldBindUri が失敗する。
// 形がおかしいまま DB に渡すと Postgres がエラーを返して 500 になるので、ここで止める
type OrderURI struct {
	ID string `uri:"id" binding:"required,uuid"`
}

// CheckoutItem はカートの1行（どの商品を何個）
type CheckoutItem struct {
	ProductID int64 `json:"product_id" binding:"required"`
	Quantity  int   `json:"quantity" binding:"required,min=1"`
}
