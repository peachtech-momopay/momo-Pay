package response

// ProductScan は GET /products/scan で返す形（docs/api.md）。
// 在庫数そのものは返さず、在庫があるかだけを InStock で伝える
type ProductScan struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	VolumeML *int   `json:"volume_ml"` // 容量（ml）。容量で分かれない商品は null
	Price    int    `json:"price"`
	InStock  bool   `json:"in_stock"`
}

// StaffProduct は GET /staff/products の1件と、POST /staff/products で返す形（docs/api.md）。
// スタッフ向けなので、在庫数そのものを Quantity で返す
type StaffProduct struct {
	ID       int64  `json:"id"`
	Barcode  string `json:"barcode"`
	Name     string `json:"name"`
	VolumeML *int   `json:"volume_ml"` // 容量（ml）。容量で分かれない商品は null
	Price    int    `json:"price"`
	Quantity int    `json:"quantity"`
}
