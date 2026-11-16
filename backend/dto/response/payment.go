package response

// Checkout は POST /checkout で返す形（docs/api.md）。
// ClientSecret はフロントの Payment Element に渡す。TotalAmount は DB の価格で計算した合計（円）
type Checkout struct {
	OrderID      string `json:"order_id"`
	ClientSecret string `json:"client_secret"`
	TotalAmount  int    `json:"total_amount"`
}
