package response

// Stock は POST /staff/stock で返す形（docs/api.md）。Quantity は足したあとの在庫数
type Stock struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	VolumeML *int   `json:"volume_ml"` // 容量（ml）。容量で分かれない商品は null
	Quantity int    `json:"quantity"`
}
