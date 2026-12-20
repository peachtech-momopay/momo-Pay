package response

// Checkout は POST /checkout で返す形（docs/api.md）。
// ClientSecret はフロントの Payment Element に渡す。TotalAmount は DB の価格で計算した合計（円）
type Checkout struct {
	OrderID      string `json:"order_id"`
	ClientSecret string `json:"client_secret"`
	TotalAmount  int    `json:"total_amount"`
}

// Order は GET /orders/{id} で返す形（docs/api.md）。
// Status は pending / paid / refunded / canceled。完了画面はこれが pending でなくなるまで数秒おきに呼ぶ
type Order struct {
	OrderID     string `json:"order_id"`
	Status      string `json:"status"`
	TotalAmount int    `json:"total_amount"`
}
